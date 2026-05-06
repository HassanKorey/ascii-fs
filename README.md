
```

                    _ _                    _           __     
     /\            (_|_)        /\        | |         / _|    
    /  \   ___  ___ _ _ ______ /  \   _ __| |_ ______| |_ ___ 
   / /\ \ / __|/ __| | |______/ /\ \ | '__| __|______|  _/ __|
  / ____ \\__ \ (__| | |     / ____ \| |  | |_       | | \__ \
 /_/    \_\___/\___|_|_|    /_/    \_\_|   \__|      |_| |___/
                                                              
                                                              
```                                                                                      

## Table Of Content

- [Description](#description)
- [Installation](#Installation)
- [Instructions & Usage](#instructions--usage)
- [Project Structure](#project-structure)
- [Example](#example)
- [Limitations](#limitations)

## Description

A Go-based ASCII-art generator supporting multiple banner templates and dynamic command-line arguments.

## Installation
```sh

git clone https://acad.learn2earn.ng/git/eagbo/ascii-art-fs

cd ascii-art-fs

go build ./...

```

## Instructions & Usage

To use this programme you have to pass in three arguments, which includes a string and a banner

```sh
go run . [string] [banner]
```

## Project Structure

├── banners
│   ├── shadow.txt
│   ├── standard.txt
│   └── thinkertoy.txt
├── go.mod
├── logic.go
├── main.go
└── README.md

## Example

- Input
```sh
go run . "Hello" standard
```

- Output

```
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  

```