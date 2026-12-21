<?php

namespace Implicit\ScalarPropertyOffsets;

final class Counter
{
    public int $count = 0;

    public string $label = '';

    public ?int $limit = null;
}

function written(Counter $counter): void
{
    $counter->count['a'] = 1;
    $counter->count[] = 1;
    $counter->label['a'] = 'x';
    $counter->limit['a'] = 1;
}
