<?php

namespace Features\Hooks;

use function PHPStan\dumpType;

class Hooked
{
    private int $stored = 0;

    public int $virtual {
        get => $this->stored * 2;
    }

    public string $backed = 'a' {
        get => strtoupper($this->backed);
        set => strtolower($value);
    }

    public string $wider {
        get => $this->wider;
        set(string|int $value) {
            dumpType($value);
            $this->wider = (string) $value;
        }
    }

    public int $writeOnly {
        set {
            dumpType($value);
            dumpType(__PROPERTY__);
            $this->stored = $value;
        }
    }

    public int $badGet {
        get => 'text';
    }

    public int $badSet {
        set => 'text';
    }

    public int $noReturn {
        get {
        }
    }

    /** @var list<string> */
    public array $list {
        get {
            dumpType($this->list);

            return $this->list;
        }
        set {
            dumpType($value);
            $this->list = $value;
        }
    }

    final public int $locked {
        get => 1;
    }

    public function __construct(public int $promoted { set => $value + 1; })
    {
        dumpType($this->promoted);
    }
}

function read(Hooked $h): void
{
    dumpType($h->virtual);
    dumpType($h->backed);
    dumpType($h->wider);
    dumpType($h->writeOnly);
    dumpType($h->list);
    dumpType($h->promoted);
}

function write(Hooked $h): void
{
    $h->virtual = 1;
    $h->backed = 5;
    $h->wider = 5;
    $h->wider = [];
    $h->writeOnly = 5;
    $h->writeOnly = 'x';
    $h->backed .= 'x';
}

interface HasName
{
    public string $name { get; }
    public int $both { get; set; }
}

class Implements_ implements HasName
{
    public string $name = 'x';
    public int $both {
        get => 1;
    }
}

class Missing implements HasName
{
}

class WrongType implements HasName
{
    public int $name = 1;
    public int $both = 1;
}

abstract class AbstractHooks
{
    abstract public int $x { get; set; }
    abstract protected string $y { get; }
}

class ConcreteHooks extends AbstractHooks
{
    public int $x = 1;
}

class FinalHook
{
    public int $x {
        final get => 1;
    }
}

function interfaced(HasName $n): void
{
    dumpType($n->name);
    $n->name = 'x';
    $n->both = 5;
    $n->both = 'x';
}
