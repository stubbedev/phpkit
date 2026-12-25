<?php

namespace PropertyExistence;

class Base
{
    private int $hidden = 1;
    protected int $kept = 1;

    public function hidden(): int { return $this->hidden; }
}

/** @property int $tagged */
class Known extends Base
{
    public int $open = 1;
    public static int $shared = 1;
    private int $own = 1;

    public function __get(string $name): int { return $this->own; }

    public function always(): void
    {
        if (property_exists($this, 'open')) {
            echo 1;
        }
        if (property_exists($this, 'shared')) {
            echo 1;
        }
        if (property_exists($this, 'kept')) {
            echo 1;
        }
        if (!property_exists($this, 'open')) {
            echo 1;
        }
        echo property_exists($this, 'open') ? 1 : 2;
        if (rand(0, 1) && property_exists($this, 'open')) {
            echo 1;
        }
    }

    public function unknown(string $name): void
    {
        if (property_exists($this, 'hidden')) {
            echo 1;
        }
        if (property_exists($this, 'Open')) {
            echo 1;
        }
        if (property_exists($this, 'tagged')) {
            echo 1;
        }
        if (property_exists($this, 'missing')) {
            echo 1;
        }
        if (property_exists($this, $name)) {
            echo 1;
        }
        if (property_exists(self::class, 'open')) {
            echo 1;
        }
        if (property_exists(static::class, 'open')) {
            echo 1;
        }
    }

    public function leaves(): int
    {
        if (property_exists($this, 'open')) {
            return 1;
        }
        return 2;
    }
}

final class Closed
{
    private int $own = 1;

    public function own(): int { return $this->own; }
}

interface Hooked
{
    public int $x { get; }
}

class Other
{
    public int $open = 1;
}

function outside(Known $known, Closed $closed, Hooked $hooked, Known|Other $both, Known|Closed $either, ?Known $null, object $any): void
{
    if (property_exists($known, 'open')) {
        echo 1;
    }
    if (property_exists($closed, 'own')) {
        echo 1;
    }
    if (property_exists($hooked, 'x')) {
        echo 1;
    }
    if (property_exists($both, 'open')) {
        echo 1;
    }
    if (property_exists($either, 'open')) {
        echo 1;
    }
    if (property_exists($null, 'open')) {
        echo 1;
    }
    if (property_exists($any, 'open')) {
        echo 1;
    }
    if (property_exists($known, 'own')) {
        echo 1;
    }
}

trait Asking
{
    public function asks(): void
    {
        if (property_exists($this, 'open')) {
            echo 1;
        }
    }
}

class First
{
    use Asking;
    public int $open = 1;
}

class Second
{
    use Asking;
}
