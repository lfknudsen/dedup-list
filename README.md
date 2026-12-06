# Dedup-List

Given a JSON output from [dupe-krill](https://github.com/kornelski/dupe-krill),
either list the sets of duplicates in a human-readable format, or
go through each of them with the option to delete one of the duplicates in each
set.

Note that choosing to delete a file through this programme doesn't
affect the underlying .json file which was output from `dupe-krill`.\
If you delete some of the duplicates and close this programme before
getting through the whole list, you will want to re-run `dupe-krill`
before executing this programme again on the same .json.

## Dependencies

Requires [dupe-krill](https://github.com/kornelski/dupe-krill) installed on your PATH.

## Setup

```
go build
```

## Usage

First execute `dupe-krill` to get a list of duplicate file-sets:
```
dupe-krill -d --json . > results.json
```

Then, to list each set in a readable format:
```
dedup-list results.json
```

Otherwise, to go through each file-set in turn with the option to delete one, execute:

```
dedup-list --act results.json
```

You can also work with only a subset of the data:
```
dedup-list --search <search term> [--act] results.json
```

## Usage (in short)
```
Usage: dedup-list [OPTIONS] <filename>

Options:
  -a, --act[=true|false]   If true, the programme will go through each entry
                             and allow the user to delete one of the duplicates.
  -s, --search string      Search entries for the given search term
```
