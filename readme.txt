# Go Reloaded

## Description

**Go Reloaded** is a Go program that reads a text file, applies formatting and correction rules, and writes the modified text to another file.

## Features

* Convert numbers: `(hex)` and `(bin)` to decimal
* Text transformations: `(up)`, `(low)`, `(cap)`
* Apply transformations to multiple words `(up, n)`
* Fix punctuation spacing
* Replace **a → an** before vowels or **h**

## Installation

Clone the repository and navigate into the project folder:

```bash
git clone https://learn.zone01kisumu.ke/git/bnduko/go-reloaded
cd go-reloaded
```

## Creating an Input File

You can create your own sample text file:

```bash
nano sample.txt
```

This opens the editor where you can type or paste your text.

Save and exit:

```
CTRL + S   # save
CTRL + X   # exit
```

## Usage

Run the program with an input file and an output file:

```bash
go run . input.txt output.txt
```

Example:

```bash
go run . sample.txt result.txt
```

## View the Result

```bash
cat result.txt
```
