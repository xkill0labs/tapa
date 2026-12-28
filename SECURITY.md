# security policy

tapa reads raw linux evdev packets to detect when a key is pressed, skips the keycode bytes (`buf[18:20]`) completely, and has zero network code. so there's not much attack surface here, which is how i like it.

still, if you somehow find a security or privacy bug, please don't dump it in a public issue. open a private security advisory on github and i'll look at it properly.
