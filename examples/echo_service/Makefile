.PHONY: default clean request
default: clean 
clean:
	make -C ./production clean
	make -C ./routing clean
	make -C ./x_adapter_http clean
	make -C ./x_adapter_https clean
	make -C ./x_adapter_meshtastic clean
	make -C ./x_adapter_tcp clean
	make -C ./x_adapter_udpdht clean
	make -C ./x_anonymity_silent clean
	make -C ./x_mode_multiplicative clean
	make -C ./x_scheme_hybrid clean
	make -C ./x_scheme_symmetric clean
request:
	./_request/raw/request.sh
