#!/usr/bin/env python3

import argparse
import asyncio
import json
import os
import sys
import urllib.parse
import urllib.request

from mcp import ClientSession
from mcp.client.stdio import StdioServerParameters, stdio_client

DEFAULT_GEOCODER_URL = "https://msearch.gsi.go.jp/address-search/AddressSearch"
DEFAULT_TARGET_APIS = [1, 3, 4, 5, 7, 8, 9, 10, 11, 13, 14, 17, 23, 25, 26, 27, 28, 29, 30]


def parse_args():
    parser = argparse.ArgumentParser(
        description="Geocode an address and call mlit-geospatial-mcp/get_multi_api directly."
    )
    parser.add_argument("--address", help="Street address to geocode with the GSI API.")
    parser.add_argument("--lat", type=float, help="Latitude. Use with --lon instead of --address.")
    parser.add_argument("--lon", type=float, help="Longitude. Use with --lat instead of --address.")
    parser.add_argument(
        "--target-apis",
        default=",".join(str(api_id) for api_id in DEFAULT_TARGET_APIS),
        help="Comma-separated target API IDs. Default: %(default)s",
    )
    parser.add_argument("--distance", type=int, default=425, help="Search distance in meters.")
    parser.add_argument("--year", type=int, default=2024, help="Target year.")
    parser.add_argument("--timeout", type=int, default=90, help="Tool timeout in seconds.")
    parser.add_argument(
        "--verbose",
        action="store_true",
        help="Print progress logs to stderr.",
    )
    parser.add_argument(
        "--raw",
        action="store_true",
        help="Print the full tool payload instead of the summarized view.",
    )
    return parser.parse_args()


def normalize(value):
    return (
        value.strip()
        .lower()
        .replace(" ", "")
        .replace("\u3000", "")
        .replace("-", "")
        .replace("丁目", "")
        .replace("番", "")
        .replace("号", "")
    )


def geocode_address(address):
    base_url = os.environ.get("GSI_GEOCODER_URL", DEFAULT_GEOCODER_URL)
    url = base_url + "?" + urllib.parse.urlencode({"q": address})
    with urllib.request.urlopen(url, timeout=10) as response:
        payload = json.load(response)

    if not payload:
        raise RuntimeError(f"no coordinates found for {address!r}")

    normalized_query = normalize(address)
    best = payload[0]
    for candidate in payload:
        title = candidate.get("properties", {}).get("title", "")
        if normalized_query in normalize(title):
            best = candidate
            break

    coordinates = best.get("geometry", {}).get("coordinates", [])
    if len(coordinates) < 2:
        raise RuntimeError(f"geocode response for {address!r} did not include coordinates")

    return {
        "query": address,
        "resolvedAddress": best.get("properties", {}).get("title", address),
        "lon": coordinates[0],
        "lat": coordinates[1],
    }


def summarize_api_result(item):
    if not isinstance(item, dict):
        return {"kind": type(item).__name__, "value_preview": str(item)[:200]}

    file_name = item.get("file_name")
    data = item.get("data")
    summary = {"file_name": file_name}

    if isinstance(data, dict):
        if data.get("type") == "FeatureCollection":
            summary["kind"] = "FeatureCollection"
            summary["feature_count"] = len(data.get("features") or [])
        elif "error" in data:
            summary["kind"] = "error"
            summary["error"] = data.get("error")
        else:
            summary["kind"] = "object"
            summary["keys"] = sorted(data.keys())
    elif isinstance(data, list):
        summary["kind"] = "list"
        summary["count"] = len(data)
    elif data is None:
        summary["kind"] = "null"
    else:
        summary["kind"] = type(data).__name__
        summary["value_preview"] = str(data)[:200]

    return summary


async def call_tool(lat, lon, target_apis, distance, year, timeout, verbose):
    python_path = os.environ.get("MLIT_PYTHON_PATH")
    server_path = os.environ.get("MLIT_SERVER_PATH")
    library_api_key = os.environ.get("LIBRARY_API_KEY", "")
    server_dir = os.path.dirname(server_path) if server_path else ""
    project_dir = os.path.dirname(server_dir) if server_dir else ""

    if not python_path:
        raise RuntimeError("MLIT_PYTHON_PATH is required")
    if not server_path:
        raise RuntimeError("MLIT_SERVER_PATH is required")
    if not library_api_key:
        raise RuntimeError("LIBRARY_API_KEY is required")

    params = StdioServerParameters(
        command=python_path,
        args=[server_path],
        cwd=project_dir,
        env={
            "LIBRARY_API_KEY": library_api_key,
            "PYTHONPATH": server_dir,
            "PYTHONUNBUFFERED": "1",
            "LOG_LEVEL": os.environ.get("LOG_LEVEL", "WARNING"),
        },
    )

    async with stdio_client(params) as (read, write):
        if verbose:
            print("starting MCP session...", file=sys.stderr)
        async with ClientSession(read, write) as session:
            try:
                await asyncio.wait_for(session.initialize(), timeout=timeout)
            except TimeoutError as exc:
                raise RuntimeError(f"session.initialize timed out after {timeout} seconds") from exc
            if verbose:
                print("session initialized", file=sys.stderr)
            try:
                if verbose:
                    print("calling get_multi_api...", file=sys.stderr)
                result = await asyncio.wait_for(
                    session.call_tool(
                        "get_multi_api",
                        {
                            "lat": lat,
                            "lon": lon,
                            "target_apis": target_apis,
                            "distance": distance,
                            "year": year,
                            "save_file": False,
                        },
                    ),
                    timeout=timeout,
                )
            except TimeoutError as exc:
                raise RuntimeError(f"get_multi_api timed out after {timeout} seconds") from exc
            if verbose:
                print("tool call completed", file=sys.stderr)
            if not result.content:
                raise RuntimeError("tool returned no content")
            return json.loads(result.content[0].text)


async def async_main():
    args = parse_args()
    if args.address:
        location = geocode_address(args.address)
    elif args.lat is not None and args.lon is not None:
        location = {
            "query": "",
            "resolvedAddress": "",
            "lat": args.lat,
            "lon": args.lon,
        }
    else:
        raise RuntimeError("provide either --address or both --lat and --lon")

    target_apis = [int(part) for part in args.target_apis.split(",") if part.strip()]
    payload = await call_tool(
        location["lat"],
        location["lon"],
        target_apis,
        args.distance,
        args.year,
        args.timeout,
        args.verbose,
    )

    if args.raw:
        output = payload
    else:
        data = payload.get("data", {})
        api_results = data.get("api_results") or []
        output = {
            "status": payload.get("status"),
            "location": location,
            "input": data.get("input"),
            "api_result_count": len(api_results),
            "summaries": [summarize_api_result(item) for item in api_results],
        }

    json.dump(output, sys.stdout, ensure_ascii=False, indent=2)
    sys.stdout.write("\n")


def main():
    try:
        asyncio.run(async_main())
    except KeyboardInterrupt:
        raise SystemExit(130)
    except Exception as exc:
        print(f"error: {exc}", file=sys.stderr)
        raise SystemExit(1)


if __name__ == "__main__":
    main()
