# General usage of SISR

SISR is designed to be used a tray application that runs in the background,  
**effectively replacing Steam's Desktop configuration with added gamepad support**.  

This allows you to use SISR with **any** game or application,
**regardless** of whether it is launched from Steam or not.

!!! danger "Under construction"
    SISR does not detect normal Steam game launches **yet!**  
    The application thus needs to be stopped manually **before** using Games/Application
    that normally work fine with Steam Input  

    **Soon™**

!!! tip "Non-Tray usage"
    If you do not want tray behaviour and instead prefer to run SISR via Steam
    with an individual Steam Input configuration per game/application,
    refer to the [Multiple Configurations / GlosSI like usage](./multi_configs.md) guide instead.

---

## Usage

!!! warning inline end "Controller connections"
    By default SISR requires all controllers to be connected before launching SISR itself.  
    This generally helps to prevent **some** potential controller duplication issue

    If you do not want this behaviour and require to have controllers connected/disconnected dynamically,
    you can disable this behaviour  
    See: [Config](../../config/config)

After [installation](../getting-started/installation.md), simply launch SISR **outside of Steam**
via the Desktop or Start Menu shortcut.  

Your steam Input enabled controllers should now be redirected to emulated Xbox360 controllers
that are indistinguishable from real hardware and work with any game/application.

### Tray menu

You can access some SISR options by right-clicking the system tray icon  
![SISR System Tray Icon](../../assets/SISR-tray.png)

| Option | Description |
| --- | --- |
| Show UI / Hide UI | Toggles the SISR UI providing general information and a few more options |
| Enable Steam Overlay | Toggles the Steam overlay as borderless-window. Does not work in exclusive fullscreen, _use borderless window instead_. Does **currently** also _not_ work with UWP games. |
| Show Steam Controllerconfig | Opens the currently used Steam Input configuration |
| Allow Desktop Config | Uses Steams Desktop-Configuration; Otherwise (when **unchecked**) the Steam Input layout of SISR is used and enforced |
| Quit | Exits the application |

!!! tip "Tray menu"
    The tray menu is also available if you have launched SISR via Steam as described in the [Multiple Configurations / GlosSI like usage](./multi_configs.md) guide.

### Controller battery level

While a controller that reports its battery level (e.g. Steam Controller 2) is connected,
the SISR tray icon shows its battery percentage instead of the SISR logo (Windows only).  
With multiple controllers, the lowest battery level is shown.
Hover the tray icon to see the battery level of every controller.

| Icon color | Meaning |
| --- | --- |
| Gray | Running on battery |
| Red | Running on battery, 20% or lower |
| Green | Charging / charged |

The battery level can be turned off in the Quick Settings of the SISR UI or with `--tray.battery=false`  
See: [Config](../../config/config)

!!! tip "Windows 11"
    Windows 11 hides new tray icons behind the `^` arrow by default.  
    To always see the battery level, enable SISR in
    _Settings → Personalization → Taskbar → Other system tray icons_
    or drag the icon from the `^` menu onto the taskbar.

### SISR UI / Overlay

SISR provides a basic information and debug UI that can be accessed
by right-clicking the tray icon and selecting "Show UI"  

It shows detected controllers and their status as well as some basic information  
as well as allowing you to change a few settings on the fly  
or even allowing you to change the emulated controller type without restarting SISR

![SISR UI](../../assets/SISR-overlay.png)

!!! tip "Gamepad navigation"

    The UI is currently **only** mouse navigable, but don't worry

    You can use Steams Chord configuration to navigate the SISR UI with a gamepad as well!
    Simply **hold down** the "Steam"/"Guide"/"Playstation" button and your right-stick/trackpad will move the cursor.  
    The Right and Left Triggers act as left and right mouse buttons respectively.

### Configuration

If you want to change the default configuration of SISR, for example to emulate Playstation controller by default  
you can do by creating a config file in:  

- 🪟 Windows: `%APPDATA%\SISR\config\SISR.toml`  
- 🐧 Linux: `$XDG_CONFIG_HOME/sisr/SISR.toml`

### Example: Emulate DualShock4 controllers by default

```toml
[controller_emulation]
default_controller_type = "dualshock4"

[steam]
# explicit Steam path, normally not needed and auto-detected
steam_path = "C:/Program Files (x86)/Steam"
```

For more information and full list of all options see: [Configuration](../../config/config.md)
