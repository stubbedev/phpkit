<?php

namespace Reached;

final class Halt extends \Exception {}

/** @return never */
function halts()
{
    throw new Halt();
}

function after(int $i): int
{
    if ($i > 0) {
        return 1;
        echo 'after return';
    }
    if (is_string($i)) {
        echo 'never a string';
    }
    foreach ([] as $none) {
        echo 'no item';
    }
    while (true) {
        if ($i++ > 9) {
            break;
        }
        continue;
        echo 'after continue';
    }
    halts();
    echo 'after never';
}

trait Idle
{
    public function idle(): void
    {
        echo 'in an unused trait';
    }
}

trait Busy
{
    public function busy(): void
    {
        echo 'in a used trait';
    }
}

final class User
{
    use Busy;
}
