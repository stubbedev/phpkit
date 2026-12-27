<?php

declare(strict_types=1);

namespace ForeignUnset;

final class Lazy
{
    public int $size = 1;

    public function __construct(private \Closure $call)
    {
        unset($this->size);
    }

    public function __get(string $name): int
    {
        ($this->call)();
        return 1;
    }
}

class Plain
{
    public int $length = 1;
}

final class Proxy extends Plain
{
    public function __construct(private \Closure $call)
    {
        unset($this->length);
    }

    public function __get(string $name): int
    {
        ($this->call)();
        return 1;
    }
}

function size(Lazy $lazy): int
{
    return $lazy->size;
}

function length(Plain $plain): int
{
    return $plain->length;
}

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function own(bool &$go, Lazy $lazy): void
{
    $go = true;
    echo $lazy->size;
    show($go === true);
    $go = true;
    echo size($lazy);
    show($go === true);
}

function beneath(bool &$go, Plain $plain): void
{
    $go = true;
    echo $plain->length;
    show($go === true);
    $go = true;
    echo length($plain);
    show($go === true);
}
