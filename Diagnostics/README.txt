Ammar-net 1.8.1 | Windows x64 diagnostic

1. Leave both connections up. Check that the tray says Merging.
2. While the PowerShell job is downloading, open Check-Merge.exe in your normal account. Wait 12 seconds and take a screenshot.
3. For comparison, start a fresh multi-connection IDM download while Merging is already shown. Run the check again. Avoid running other heavy downloads during each sample.

Windows RX is the overall adapter receive speed. Tunnel RX counts incoming payload handled by Ammar-net. Protocol overhead creates some difference. Large Windows RX and little tunnel RX suggest traffic outside the tunnel. High tunnel rates on both adapters for the same app indicate that both carried data within that window. Idle sockets can be counted as established. New counts sockets opened during sampling, so zero does not mean no connections exist. A single TCP stream keeps one route. This check cannot tell which file is on each socket.

This unsigned standalone diagnostic reads local status and displays aggregate counts. It uses built-in Windows PowerShell for a local snapshot of selected apps' TCP sockets. No settings changed, downloads started or data sent. The display may include application and adapter names. Redact private details before sharing. Source and a synthetic test are included.
