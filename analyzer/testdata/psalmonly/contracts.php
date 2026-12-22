<?php

namespace App\Contracts;

/** @psalm-immutable */
class Point
{
    public int $x = 0;

    /** @psalm-pure */
    public static function origin(): int
    {
        return 0;
    }

    public function x(): int
    {
        return $this->x;
    }
}

final class Movable extends Point {}

/** @psalm-immutable */
final class Fixed extends Point
{
    /** @psalm-capabilities read-props|write-this-props */
    #[\Override]
    public function x(): int
    {
        return $this->x;
    }
}

class Loose
{
    public int $x = 0;
}

/** @psalm-immutable */
final class Tight extends Loose {}

/** @psalm-external-mutation-free */
final class Tighter extends Loose {}

/** @psalm-immutable */
interface Readable
{
    public function read(): string;
}

final class Reader implements Readable
{
    #[\Override]
    public function read(): string
    {
        return '';
    }
}

/** @psalm-mutable */
interface Writable
{
    public function write(string $text): void;
}

interface Undecided
{
    public function decide(): bool;
}

interface Marker {}
