from typing import Any
from datetime import datetime
from pathlib import Path
from mcp.server.fastmcp import FastMCP

# Initialize FastMCP server
mcp = FastMCP("diary")

# Constants
DIARY_ENTRIES_PATH = Path(__file__).parent.parent / "entries"

# Storage for diary entries
diary_entries: list[dict[str, str]] = []


def load_diary_entries():
    """Load all diary entries from the entries directory into memory."""
    global diary_entries
    diary_entries = []

    if not DIARY_ENTRIES_PATH.exists():
        return

    for entry_file in DIARY_ENTRIES_PATH.glob("*.txt"):
        try:
            # Extract date from filename (e.g., 2025-12-06.txt)
            date_str = entry_file.stem
            # Validate date format
            datetime.strptime(date_str, "%Y-%m-%d")

            # Read the entry text
            text = entry_file.read_text(encoding="utf-8")

            diary_entries.append({
                "date": date_str,
                "text": text
            })
        except Exception:
            # Skip files that don't match expected format
            continue

    # Sort entries by date (newest first)
    diary_entries.sort(key=lambda x: x["date"], reverse=True)


def _validate_date(date_str: str) -> bool:
    """Validate date string is in YYYY-MM-DD format."""
    try:
        datetime.strptime(date_str, "%Y-%m-%d")
        return True
    except ValueError:
        return False


def _filter_by_date_range(entries: list[dict[str, str]], start_date: str | None, end_date: str | None) -> tuple[list[dict[str, str]], str | None]:
    """Filter entries by date range. Returns (filtered_entries, error_message)."""
    filtered = entries

    if start_date:
        if not _validate_date(start_date):
            return [], f"Invalid start_date format: {start_date}. Use YYYY-MM-DD."
        filtered = [e for e in filtered if e["date"] >= start_date]

    if end_date:
        if not _validate_date(end_date):
            return [], f"Invalid end_date format: {end_date}. Use YYYY-MM-DD."
        filtered = [e for e in filtered if e["date"] <= end_date]

    return filtered, None


def _filter_by_query(entries: list[dict[str, str]], query: str | None) -> list[dict[str, str]]:
    """Filter entries by search query. If query is None, returns all entries."""
    if not query:
        return entries

    query_lower = query.lower()
    return [e for e in entries if query_lower in e["text"].lower()]


def _format_entries(entries: list[dict[str, str]], max_entries: int = 10, max_text_length: int = 5000) -> list[str]:
    """Format entries for display."""
    results = []
    for entry in entries[:max_entries]:
        text = entry["text"]
        if len(text) > max_text_length:
            text = text[:max_text_length] + "..."

        results.append(f"""Date: {entry["date"]}
{text}
""")
    return results


def _build_no_results_message(query: str | None, start_date: str | None, end_date: str | None) -> str:
    """Build error message when no results are found."""
    date_range = ""
    if start_date or end_date:
        date_range = f" between {start_date or 'start'} and {end_date or 'end'}"

    if query:
        return f"No entries found matching '{query}'{date_range}."
    return f"No entries found{date_range}."


@mcp.tool()
async def search_diary(query: str | None = None, start_date: str | None = None, end_date: str | None = None) -> str:
    """Search diary entries by keyword and optional date range.

    Args:
        query: Optional search term to find in diary entries (case-insensitive). If not provided, returns all entries in the date range.
        start_date: Optional start date filter in YYYY-MM-DD format
        end_date: Optional end date filter in YYYY-MM-DD format
    """
    if not diary_entries:
        return "No diary entries found."

    # Filter by date range
    filtered_entries, error = _filter_by_date_range(diary_entries, start_date, end_date)
    if error:
        return error

    # Filter by query
    matches = _filter_by_query(filtered_entries, query)

    # Handle no results
    if not matches:
        return _build_no_results_message(query, start_date, end_date)

    # Format results
    formatted_results = _format_entries(matches)
    search_desc = f"matching '{query}' " if query else ""
    header = f"Found {len(matches)} entries {search_desc}(showing top {len(formatted_results)}):\n"

    return header + "\n---\n".join(formatted_results)


def main():
    # Load diary entries on startup
    load_diary_entries()
    print(f"Loaded {len(diary_entries)} diary entries")

    # Run the MCP server
    mcp.run(transport="stdio")


if __name__ == "__main__":
    main()
