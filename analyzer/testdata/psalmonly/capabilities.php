<?php

namespace App\Capabilities;

/** @psalm-immutable */
class Reading
{
    public function first(): int
    {
        return 1;
    }

    public function second(): int
    {
        return 1;
    }
}

/** @psalm-immutable */
final class Loosened extends Reading
{
    /** @psalm-capabilities read-props|write-this-props */
    #[\Override]
    public function first(): int
    {
        return 2;
    }

    /** @psalm-capabilities read-props */
    #[\Override]
    public function second(): int
    {
        return 2;
    }
}

interface Source
{
    /** @psalm-capabilities read-props|io */
    public function read(): int;

    /** @psalm-pure */
    public function size(): int;
}

final class Unstated implements Source
{
    #[\Override]
    public function read(): int
    {
        return 2;
    }

    /** @psalm-capabilities read-props|io */
    #[\Override]
    public function size(): int
    {
        return 2;
    }
}

/** @psalm-capabilities read-props|io */
final class Stated implements Source
{
    #[\Override]
    public function read(): int
    {
        return 2;
    }

    /** @psalm-pure */
    #[\Override]
    public function size(): int
    {
        return 2;
    }
}
