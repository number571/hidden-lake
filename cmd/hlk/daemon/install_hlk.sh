#!/bin/bash

mkdir -p ~/.config/systemd/user

echo "
[Unit]
Description=HiddenLakeKernel

[Service]
ExecStart=$HOME/.hidden-lake/bin/hlk_amd64_linux --path $HOME/.hidden-lake/etc
Restart=always
RestartSec=10

[Install]
WantedBy=default.target
" > ~/.config/systemd/user/hidden-lake-kernel.service

mkdir -p ~/.hidden-lake/bin
cd ~/.hidden-lake/bin && \
    rm -f hlk_amd64_linux && \
    wget https://github.com/number571/hidden-lake/releases/latest/download/hlk_amd64_linux && \
    chmod +x hlk_amd64_linux

# loginctl enable-linger $USER
# loginctl show-user $USER | grep Linger

systemctl --user daemon-reload
systemctl --user enable hidden-lake-kernel.service
systemctl --user restart hidden-lake-kernel.service
