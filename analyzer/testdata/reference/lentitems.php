<?php

namespace LentItems;

class Writes
{
    /** @param array<string, int> $a */
    public function __construct(array $a)
    {
        $a['x'] = 5;
    }

    /** @param array<string, int> $a */
    public function written(array $a): int
    {
        $a['x'] = 5;

        return 1;
    }
}

class Loops
{
    /** @param array<string, int> $a */
    public function __construct(array $a)
    {
        foreach ($a as &$v) {
            $v = 5;
        }
    }
}

class Passes
{
    /** @param array<string, int> $a */
    public function __construct(array $a)
    {
        new Writes($a);
    }
}

class Reads
{
    public int $n = 0;

    /** @param array<string, int> $a */
    public function __construct(array $a)
    {
        $this->n = count($a);
    }
}

function lent(Writes $w): int
{
    $v = 1;
    $r = ['x' => &$v];
    new Writes($r);
    new Loops($r);
    new Passes($r);
    $w->written($r);
    new Reads($r);

    return $v;
}

function copied(int $v): void
{
    $r = ['x' => $v];
    new Writes($r);
    new Loops($r);
    new Passes($r);
    new Reads($r);
}
