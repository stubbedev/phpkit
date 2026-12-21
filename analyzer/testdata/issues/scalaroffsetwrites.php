<?php

namespace App\ScalarOffsetWrites;

interface Registry
{
}

function keyed(int $count): void
{
    $count['a'] = 1;
}

function appended(?int $count): void
{
    $count[] = 1;
}

function nested(int $count): void
{
    $count['a']['b'] = 1;
}

function coalesced(int $count): void
{
    $count['a'] ??= 1;
}

function compound(int $count): void
{
    $count['a'] .= 'x';
}

/**
 * @return array{array<string, int>, string}
 */
function vivified(): array
{
    $fresh['a'] = 1;
    $text = 'abc';
    $text[0] = 'x';
    return [$fresh, $text];
}

final class Holder
{
    public function __construct(private Registry $registry)
    {
    }

    public function store(string $name): void
    {
        $this->registry['config']['first'] = $name;
        $this->registry['config']['second'] = $name;
    }
}
