# Third-Party Notices

This project includes or depends on the following open-source software. Refer to each upstream repository for complete license text and notices.

| Component | Version | License |
|---|---|---|
| Wails | v3.0.0 | MIT |
| BaiduPCS-Go (`baidupcs`) | v4.0.2 | Apache-2.0 |
| Baidu-Login (`bdcrypto`, linked through BaiduPCS-Go) | v1.4.1 | GPL-3.0 |
| zalando/go-keyring | v0.2.6 | MIT |
| Vue | 3.x | MIT |
| Vite | 8.x | MIT |

BaiduPCS-Go is pinned as the `third_party/BaiduPCS-Go` Git submodule. Its upstream license is available at `third_party/BaiduPCS-Go/LICENSE`. Baidu-Login is linked through `baidupcs/internal/panhome`; this is why BaiduPan Tools is distributed under GPL-3.0.
