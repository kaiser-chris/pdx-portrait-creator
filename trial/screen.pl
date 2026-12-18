# Trial only: says what the system reports about the screen when a window is placed.
undef $/; my $f=shift; open F,"<",$f or die; $_=<F>; close F;
s{(glfwGetMonitorWorkarea\(monitor, &monitorX, &monitorY, &monitorWidth, &monitorHeight\);\n)(?=\s*\n\s*// NOTE: It seems on macOS)}{$1        fprintf(stderr, "SCREEN monitors=%d index=%d workarea=%d,%d %dx%d display=%dx%d window=%dx%d\\n", monitorCount, monitorIndex, monitorX, monitorY, monitorWidth, monitorHeight, CORE.Window.display.width, CORE.Window.display.height, CORE.Window.screen.width, CORE.Window.screen.height);\n} or die "not found";
open F,">",$f; print F $_; close F;
