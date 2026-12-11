#!/bin/bash

mkdir -p ~/.config/systemd/user

echo "
[Unit]
Description=HiddenLakeAdapterUDPDHT

[Service]
ExecStart=$HOME/.hidden-lake/bin/hla-udpdht_amd64_linux --path $HOME/.hidden-lake/etc
Restart=always
RestartSec=10

[Install]
WantedBy=default.target
" > ~/.config/systemd/user/hidden-lake-adapter.udpdht.service

mkdir -p ~/.hidden-lake/bin
cd ~/.hidden-lake/bin && \
    rm -f hla-udpdht_amd64_linux && \
    wget https://github.com/number571/hidden-lake/releases/latest/download/hla-udpdht_amd64_linux && \
    chmod +x hla-udpdht_amd64_linux

# loginctl enable-linger $USER
# loginctl show-user $USER | grep Linger

systemctl --user daemon-reload
systemctl --user enable hidden-lake-adapter.udpdht.service
systemctl --user restart hidden-lake-adapter.udpdht.service
