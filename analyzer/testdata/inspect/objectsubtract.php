<?php

namespace App\Inspect;

final class Widget
{
}

interface Shape
{
}

function objectSubtract(object $o, ?object $n, bool $flag): void
{
    if ($o instanceof Widget || $n instanceof Widget) {
        return;
    }
    $once = $o;
    $nullable = $n;
    if ($o instanceof Shape) {
        return;
    }
    $twice = $o;
    $back = $flag ? $o : new Widget();
}
