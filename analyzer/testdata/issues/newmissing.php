<?php

namespace App\NewMissing;

final class Known
{
}

function run(bool $flag): void
{
    $missing = 'App\NewMissing\Missing';
    $a = new $missing();
    $either = $flag ? 'App\NewMissing\Known' : 'App\NewMissing\Absent';
    $b = new $either();
    $d = new $missing(
        1,
    );
}
