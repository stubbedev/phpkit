<?php

namespace DollarPatterns;

function m(string $line): void
{
    if (preg_match('/^a(b*)c$/', $line, $m) && isset($m[1])) {
        echo 1;
    }
    if (preg_match('/^a(b*)c$/', $line, $m)) {
        if (isset($m[1])) {
            echo 1;
        }
    }
    if (preg_match("/^  '((?:[^'\\\\]|\\\\.)*)' => $/", $line, $m)) {
        if (isset($m[1])) {
            echo 1;
        }
    }
    if (preg_match("/^  (b*) => $/", $line, $m) && isset($m[1])) {
        echo 1;
    }
}
