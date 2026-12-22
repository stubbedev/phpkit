<?php

namespace App\FunctionNames;

function existing(string $s, string $t, string $u): void {
    if (!\function_exists($f = "image{$s}")) { return; }
    \call_user_func($f, 1);
    if (\function_exists($t)) { \call_user_func($t, 1); $t(); } else { }
    if (\is_callable($u)) { \call_user_func($u, 1); }
    \call_user_func("image{$s}", 1);
    \call_user_func($s, 1);
    \call_user_func_array($s, []);
}
/** @param 'strlen'|'nope4' $l */
