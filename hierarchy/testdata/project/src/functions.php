<?php

declare(strict_types=1);

namespace App;

function half(int $of): int
{
    return intdiv($of, 2);
}

function each(Runs $one, ?Job $other): int
{
    return half($one->run()) + ($other?->run() ?? 0) + HALF(3);
}

each(new Job(), null);
$all = array_map(half(...), [1, 2]);
