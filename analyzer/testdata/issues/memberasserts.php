<?php

namespace App\MemberAsserts;

function takesInt(int $value): int
{
    return $value;
}

class Box
{
    public ?int $value = null;

    /** @phpstan-assert-if-true !null $this->value */
    public function filled(): bool
    {
        return $this->value !== null;
    }

    /** @phpstan-assert-if-true int $this->current() */
    public function counted(): bool
    {
        return $this->value !== null;
    }

    public function current(): ?int
    {
        return $this->value;
    }

    /** @phpstan-assert int $other->value */
    public static function check(Box $other): void
    {
    }

    /** @phpstan-assert Box $this */
    public function same(): void
    {
    }
}

function narrowed(Box $box, Box $other): int
{
    if ($box->filled()) {
        takesInt($box->value);
    }
    if ($box->counted()) {
        takesInt($box->current());
    }
    Box::check($other);
    return takesInt($other->value);
}

function unnarrowed(Box $box): int
{
    takesInt($box->current());
    return takesInt($box->value);
}
