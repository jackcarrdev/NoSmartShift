# NoSmartShift

A small Windows service/CLI that talks directly to Logitech mice over HID++ (via [`github.com/sstallion/go-hid`](https://pkg.go.dev/github.com/sstallion/go-hid)) to faux-permanently force SmartShift off (it does not persist on the mouse, so this rechecks every 2 seconds)

I made this because I hate the unncessary bloat of LogiOptions+ *just* to change one single setting (which in this case you can't set and uninstall!)

## Building
I build this using WSL with GCC installed via WSL, to avoid bloating up my Windows install, but this can be built on Windows.

You need golang installed: https://go.dev/doc/install

You need GCC with mingw and libudev:
```
sudo apt install build-essential gcc-mingw-w64 libudev-dev
```
Then you can build with:
```
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CXX=x86_64-w64-mingw32-g++ CC=x86_64-w64-mingw32-gcc go build -ldflags="-s -w" .
```

## Guide 
### Find your mouse

Run `list` to see only the HID++ vendor interfaces which will only include Logitech devices:

```powershell
.\nosmartshift.exe list
```

Example output:

```
VID    PID    IF#  Usage     Product
0x046d 0xb034 -1   0xff43/0x202 MX_Master_3S
```

Take note of:
- PID (`0xb034` above) the `-pid` value
- Usage page (`0xff43` above, left of the `/`) the `-usagepage` value

If your mouse connects through a Unifying/Bolt receiver instead of via USB or Bluetooth, the one you want is the receiver PID, not the mouse PID. If this is the case you'll need `-index` set to the paired device slot.  
So index should be `0x01` to `0x06`, overriding the default `0xff`.

### Test

You can run this as a process, rather than as a service - this lets you see output in the console, and is a convenient way of testing.

```powershell
.\nosmartshift.exe console -pid b034 -usagepage ff43
```

Or if using a reciever (increase as necessary):

```powershell
.\nosmartshift.exe console -pid b034 -usagepage ff43 -index 01
```

You should see something like:

```
INFO: Watching vid=0x46d pid=0xb034 usagepage=0xff43 index=0xff
INFO: SmartShift disabled
```

Disconnect/reconnect the mouse and confirm you see `SmartShift disabled` logged again within a couple of seconds. Press `Ctrl+C` to stop.  
If you don't, please do let me know.

If that doesn't work make sure to add the index if you are using a reciever:

```powershell
.\nosmartshift.exe console -pid b034 -usagepage ff43 -index 01
```

### Service Install

Once console mode works, you can set this up to run as a service.  
You will need to run cmd/powershell as admin, and put nosmartshift.exe somewhere safe, where it won't be deleted.

```powershell
.\nosmartshift.exe install -pid b034 -usagepage ff43
sc.exe start NoSmartShift
```

With a device index other than the default:

```powershell
.\nosmartshift.exe install -pid b034 -usagepage ff43 -index 01
sc.exe start NoSmartShift
```

The service should be set to start automatically on boot, so this is a one-time setup.