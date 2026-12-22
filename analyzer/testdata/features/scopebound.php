<?php
function forbid(): void {
    $a = compact(...);
    $b = func_get_args(...);
    $c = extract(...);
    $d = get_defined_vars(...);
    $e = func_num_args(...);
    $f = func_get_arg(...);
    $g = compact('a', ...);
    var_dump($a, $b, $c, $d, $e, $f, $g);
}
