<?php

namespace Undeclared\Accepted;

final class Signals
{
    /** @var array */
    private $signals = [];

    public function add($signal): void
    {
        $this->signals[] = $signal;
    }

    public function register(): void
    {
        foreach ($this->signals as $signal) {
            handler($signal);
            registered($signal);
        }
    }
}

function handler(int $signal): int
{
    return $signal;
}

function registered(int $signal): void
{
    echo $signal;
}

function labelled(int|string|null $label): void
{
    echo $label;
}

function named(string $name): void
{
    echo $name;
}

function listed(array $items): void
{
    echo count($items);
}

function takenTwice($signal): void
{
    handler($signal);
    registered($signal);
}

function taken($signal)
{
    handler($signal);

    return $signal;
}

function takenElsewhere(): void
{
    registered(taken($_GET['signal']));
}

function neverTaken($signal): void
{
    handler($signal);
    listed($signal);
}
