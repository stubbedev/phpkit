<?php

namespace OutsideWritesProven;

function kept(int &$n, \Closure $change): int
{
    $n = 1;
    $change();
    return $n;
}

function copied(int $n, \Closure $change): int
{
    $change();
    return $n;
}
