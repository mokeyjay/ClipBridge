module github.com/mokeyjay/clipbridge/client

go 1.27.5

require (
	github.com/google/uuid v1.6.0
	github.com/gorilla/websocket v1.5.3
	github.com/mokeyjay/clipbridge/shared v0.0.0
	github.com/wailsapp/wails/v3 v3.1.0
	golang.design/x/clipboard v0.11.0
	golang.org/x/sys v0.51.0
)

require (
	git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3 // indirect
	github.com/coder/websocket v1.8.16 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.4 // indirect
	golang.design/x/x11 v0.2.0 // indirect
	golang.org/x/exp/shiny v0.0.0-20261210151726-b1bff2ab1152 // indirect
	golang.org/x/image v0.49.0 // indirect
	golang.org/x/mobile v0.0.0-20261210021432-8278c22f72ca // indirect
	golang.org/x/term v0.49.0 // indirect
)

replace github.com/mokeyjay/clipbridge/shared => ../shared
