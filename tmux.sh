#!/bin/bash

tmux new-session -d -s PokedexGo

tmux rename-window -t PokedexGo:0 'nvim'

tmux send-keys -t PokedexGo:1 'nvim' C-m

tmux new-window -t PokedexGo:2 

tmux new-window -t PokedexGo:3

tmux attach -t PokedexGo


