<?php

namespace Checks\ReadsState;

#[\JetBrains\PhpStorm\Pure(true)]
function clock(): int
{
    echo 'tick';
    return 1;
}

function statements(string $s): void
{
    date('Y');
    mb_strlen($s);
    getenv('HOME');
    rand();
    clock();
}
