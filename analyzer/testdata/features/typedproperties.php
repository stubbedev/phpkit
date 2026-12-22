<?php

namespace Features\Properties;

use function PHPStan\dumpType;

class Typed
{
    public int $count = 0;
    public ?string $name = null;
    private float $ratio = 1;
    protected self $next;
    public int $wrong = 'text';
    public ?int $nullable = 'x';
    /** @var int<0, max> */
    public int $size = 0;
    public static ?Typed $instance = null;

    public function ratio(): float
    {
        dumpType($this->ratio);
        dumpType($this->next);

        return $this->ratio;
    }

    public function next(Typed $next): void
    {
        $this->next = $next;
        $this->next = null;
    }
}

function read(Typed $typed): void
{
    dumpType($typed->count);
    dumpType($typed->name);
    dumpType($typed->size);
    dumpType(Typed::$instance);
}

function write(Typed $typed): void
{
    $typed->count = 'text';
    $typed->count = 1.5;
    $typed->name = 5;
    $typed->size = -1;
    Typed::$instance = 'a';
    $typed->count = null;
}
