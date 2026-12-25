# Go for Work-AiO

Adds a **Go** tab to **Carson CLI**, the terminal and code window of Work-AiO. It finds out how a Go project is
started,
runs, debugs and stops it, and uses the version of Go that the project asks for. In the editor it marks what is
wrong in
the code.

![The Go tab](images/go.png)

## Install

It needs Work-AiO 0.3.0 or later, and Go 1.21 or later for itself. When there is no Go, the tab can download it.

1. In Carson CLI click `⚙`.
2. Enter `github.com/work-aio/aio-plugins-go`, press `Enter`, look at the programs that are shown, and click
   *Install*.
3. Choose a project and click *Go*.

## Run, debug and stop

There is one set of buttons at the top, for what is chosen in the list below:

- **Run** builds it and starts it in a tab.
- **Debug** starts it with Delve, see [Debugging](#debugging).
- **Stop** ends it, also while it is still built. It can end in good order; after 8 seconds it is ended by force.
  `Ctrl+C` in its tab does the same.

What runs has a green dot.

### Smart

When you have not chosen anything, this counts, in this order:

1. what was started last in this project,
2. the application that is chosen in GoLand,
3. the only application there is, or the one that fits best: one that is called like the repository, or like something
   that serves, such as `api` or `server`. Those in folders such as `tools` and `examples` come last.

In the menu of a project, *Smart run* and *Smart debug* start the same, and *Stop* ends everything that was started
here.

Right-click a `.go` file, or its tab, for **Run this file**: its `main`, all tests in it, or an application that uses
its package.

### By hand

The list has every `package main` of the repository, also with several modules or a `go.work`, and what is in GoLand.
Click one to choose it. **Click the sliders** beside it to change its arguments and the flags for Go, such as
`-tags dev` or `-race`. That is kept outside of the project, and GoLand is not changed.

### GoLand

*Go Build* and *Go Test* configurations are read from `.idea/workspace.xml`, `.idea/runConfigurations` and `.run` each
time, so there is nothing to import. They keep their arguments, flags, variables and working directory. The tab only
tells *that* there are some, not what is in them, because passwords can be there.

## The version of Go

*Auto* takes, in this order:

1. the Go SDK that GoLand uses for this project,
2. the newest one of the release that `go.work` or `go.mod` asks for,
3. the one that a terminal starts, if it is new enough,
4. the next newer one, or else the newest there is. Go then downloads what the project needs by itself.

It finds the ones in `PATH`, `/usr/local/go`, `~/sdk` and `~/go/pkg/mod`, and those of Homebrew, goenv, gvm, g, asdf
and
mise. You can choose another one for each project.

*Download* gets a version from [go.dev](https://go.dev/dl/) and only keeps it when its checksum is right. It is used
by
this plugin alone: what `go` means in your terminal stays the same. *Remove* deletes only what was downloaded here.

## Debugging

*Debug* needs [Delve](https://github.com/go-delve/delve). When it is not on this Mac, *Install Delve* gets it for this
plugin. It also needs the command line tools of Apple: `xcode-select --install`.

To set a breakpoint, select something in a line, right-click it, and choose **Set or remove a breakpoint**. The tab
lists
them all. They count from the next start of the debugger, which then runs until the first one.

| In Delve | |
| --- | --- |
| `continue`, `next`, `step` | On to the next breakpoint, to the next line, into the next call |
| `print NAME`, `locals`, `args` | Variables |
| `stack` | How the program got here |
| `break FILE:LINE` | Another breakpoint |
| `exit` | Ends the debugger |

Delve warns when the version of Go is much older than itself. Most things still work then.

## Mistakes in the code

Right-click a file and choose *Check file*, or turn on checks for a project in `⚙`, so that files are checked when
they
are saved. First the syntax is looked at, then `go vet` looks at the types and at what is likely wrong.

## What it does on your Mac

- It runs the scripts in [`scripts`](scripts) and the code in [`src`](src), which it builds the first time. It
  starts Go,
  Delve and your program as described above.
- It connects to `go.dev` for versions of Go. Installing Delve, and Go itself, download modules as in a terminal.
- It saves downloads, built programs and choices in `~/Library/Application Support/aio-go`. That is not encrypted,
  so do
  not write passwords into the arguments. The folder stays when you remove the plugin.

## When something does not work

| | |
| --- | --- |
| *This needs Go 1.21 or later* | Download one in the tab |
| *Delve … is not on this Mac* | Click *Install Delve* |
| *Debug* asks for a password | macOS wants to know whether programs may be debugged. `sudo DevToolsSecurity -enable` answers it for good |
| An application is missing | Its files are not built on a Mac, or it is more than 8 folders deep, or below `vendor` or `testdata` |
| A configuration of GoLand is missing | What it starts is not there any more, or it is of another kind, such as *Go Remote* |

How to write plugins is explained in [aio-plugins-guide](https://github.com/work-aio/aio-plugins-guide).
