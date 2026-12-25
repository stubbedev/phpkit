<?php
namespace Coalescedassignments;

function neverSet(): void
{
    $a ??= ($c = 1);
    echo $c;
    $n = null;
    $n ??= ($d = 1);
    echo $d;
    $i = 5;
    $i ??= ($e = 1);
    echo $e;
}
