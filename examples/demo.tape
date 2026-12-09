# Records docs/demo.gif. Run from the repository root:
#   go build -o bin/kensa ./cmd/kensa && vhs examples/demo.tape
# Requires vhs (github.com/charmbracelet/vhs), ttyd, ffmpeg and Chromium.

Output docs/demo.gif

Set Shell "bash"
Set FontSize 15
Set Width 1180
Set Height 560
Set Padding 16
Set TypingSpeed 40ms

Hide
Type "export PATH=$PWD/bin:$PATH && cd examples && clear"
Enter
Sleep 500ms
Show

Type "kensa vault"
Sleep 300ms
Enter
Sleep 4s

Type "kensa --resumen vault"
Sleep 300ms
Enter
Sleep 4s
