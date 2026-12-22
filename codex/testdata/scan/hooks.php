<?php

namespace Scan\Hooks;

class Hooked
{
    public string $backed {
        get => $this->backed;
        set => $value;
    }

    public int $virtual {
        get => 1;
    }

    public int $written {
        set {
            $this->other = $value;
        }
    }

    public string $wider {
        set(string|int $value) {
            $this->wider = (string) $value;
        }
    }

    private int $other = 1;

    public function __construct(public int $promoted { get => 1; })
    {
    }
}

interface Named
{
    public string $name { get; }
    public string $both { get; set; }
}

/** @no-named-arguments */
function positional(int $a): void
{
}

class Values
{
    const CAST = (int) '5';
    const CLOSURE = static function (int $x): int { return $x; };
    const CALLABLE = strlen(...);

    #[\Deprecated]
    const OLD = 1;

    #[\ReturnTypeWillChange]
    public function count()
    {
    }
}

enum Suit
{
    #[\Deprecated]
    case Hearts;
}

#[\Deprecated]
trait Old
{
}

#[\Deprecated]
const OLD = 1;
