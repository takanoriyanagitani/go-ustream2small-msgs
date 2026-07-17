#!/bin/bash

bin=./cmd/ustream2small-msgs/ustream2small-msgs

export ENV_PATH_TO_UNIX_SOCKET=./test.listen.sock

test -S "${ENV_PATH_TO_UNIX_SOCKET}" &&
	exec env sck="${ENV_PATH_TO_UNIX_SOCKET}" sh -c '
		echo socket "${sck}" already exists.
		echo please remove it to run this example.
		exit 1
  '

echo listening...
"${bin}"
