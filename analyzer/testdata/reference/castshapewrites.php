<?php

namespace Castshapewrites;

function joined(bool $b): void
{
    $s = (object) ['o' => 1];
    if ($b) {
        $s->o = 2;
    }
    if ($s->o === 2) {
        echo 'two';
    }
}

function looped(int $n): void
{
    $s = (object) ['o' => []];
    for ($i = 0; $i < $n; $i++) {
        if ($s->o) {
            echo 'x';
        }
        $s->o[] = $i;
    }
    if ($s->o) {
        echo 'two';
    }
}

function aliased(bool $b): void
{
    $s = (object) ['o' => 1, 'kept' => 1];
    $t = $s;
    if ($b) {
        $t->o = 2;
    }
    if ($s->o === 2) {
        echo 'two';
    }
    if ($s->kept === 2) {
        echo 'never';
    }
}

function unwritten(): void
{
    $s = (object) ['o' => 1];
    if ($s->o === 2) {
        echo 'never';
    }
}
