<?php

namespace ImplicitPurity\Destructors;

class Guard
{
    public function __destruct()
    {
        echo 'released';
    }
}

final class Scoped extends Guard {}

final class Holder
{
    private Guard $guard;

    public function __construct()
    {
        $this->guard = new Guard();
    }

    public function guard(): Guard
    {
        return $this->guard;
    }
}

final class Plain
{
    public function __construct(private ?Guard $guard = null) {}

    public function guard(): ?Guard
    {
        return $this->guard;
    }
}

function scoped(): void
{
    $guard = new Scoped();
    unset($guard);
}

function held(): void
{
    new Holder();
}

function given(): void
{
    new Plain(new Guard());
}

function anonymous(): void
{
    new class {
        public function __destruct()
        {
            echo 'released';
        }
    };
}

function idle(): void
{
    new Plain();
}

/** @phpstan-pure */
function made(): Guard
{
    return new Guard();
}

function inferred(): Guard
{
    return new Guard();
}

function plain(): Plain
{
    return new Plain();
}

function discarded(): int
{
    new Guard();
    new Holder();
    made();
    inferred();
    new Plain();
    plain();

    return 1;
}
