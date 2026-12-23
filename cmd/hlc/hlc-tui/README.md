# HLC=tui

> Client for anonymous network «Hidden Lake» written in Go &amp; Bubbletea

## Installation

```bash
$ git clone --depth 1 https://github.com/number571/hidden-lake 
$ cd hidden-lake/cmd/hlc/hlc-tui
$ go install .
```

## How it works

The `HLC=tui` connects to four Hidden Lake services: HLK (kernel), HLS=notifier, HLS=publisher, HLS=filesharer. 

- To edit connections / friends lists, used API of the `HLK`
- To ping a friend, used API of the `HLS=notifier`
- To send a text message, used API of the `HLS=publisher `
- To send a file, used API of the `HLS=publisher + HLS=filesharer`

### About file transfer

1. The file is first uploaded to the local storage with HLS=filesharer
2. Then a link to this file is sent to the interlocutor using HLS=messenger
3. The interlocutor in turn downloads the file from the remote storage with HLS=filesharer

## Supported platforms

- Windows (x86_64, arm64)
- Linux (x86_64, arm64)
- MacOS (x86_64, arm64)

## Running options

```bash 
$ hlc-tui -k {{HLK-address}} -n {{HLS=notifier-address}} -p {{HLS=publisher-address}} -f {{HLS=filesharer-address}}
# [-k, --kernel]     = address of the HLK internal address (default localhost:9572)
# [-n, --notifier]   = address of the HLS=notifier internal address (default localhost:9591)
# [-p, --publisher]  = address of the HLS=publisher internal address (default localhost:9551)
# [-f, --filesharer] = address of the HLS=filesharer internal address (default localhost:9541)
```

> [!WARNING]
> Please do not connect to Hidden Lake services outside of the `localhost` environment if you are not sure about the security of your network. Connecting via a local network is not secure if the router is connected to a service provider. Moreover, it is not safe to connect to services from the global network (connect uses pure HTTP protocol)!

## Screenshots

<table>
<tr>
  <th><b>StartPage</b></th>
  <th><b>About</b></th>
  <th><b>Connection</b></th>
  <th><b>Network</b></th>
  <th><b>Chat</b></th>
  <th><b>SendFile</b></th>
  <th><b>Logs</b></th>
  <th><b>Downloads</b></th>
  <th><b>Key</b></th>
  <th><b>NewFriend</b></th>
 </tr>
 <tr>

  <td>

   ![startpage.png](./images/screenshots/startpage.png)
  
  </td>

  <td>

   ![about.png](./images/screenshots/about.png)
  
  </td>
   
  <td>

   ![chat.png](./images/screenshots/chat.png)
  
  </td>

  <!-- <td>

   ![chat_list.png](./images/screenshots/chat_list.png)
  
  </td>
   -->
  <!-- <td>

   ![friends.png](./images/screenshots/friends.png)
  
  </td> -->

  <td>

   ![connection.png](./images/screenshots/connection.png)
  
  </td>

  <td>

   ![network.png](./images/screenshots/network.png)
  
  </td>

  <td>

   ![sendfile.png](./images/screenshots/sendfile.png)
  
  </td>

  <td>

   ![logs.png](./images/screenshots/logs.png)
  
  </td>

  <td>

   ![downloads.png](./images/screenshots/downloads.png)
  
  </td>

  <td>

   ![key.png](./images/screenshots/key.png)
  
  </td>

  <td>

   ![newfriend.png](./images/screenshots/newfriend.png)
  
  </td>
  
 </tr> 
</table>
