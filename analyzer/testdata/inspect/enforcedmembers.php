<?php

namespace Inspect\EnforcedMembers;

final class Holder
{
    public int $native = 0;

    /** @var positive-int */
    public int $refined = 1;

    /** @var int */
    public $documented = 0;

    public static string $shared = '';

    public function native(): int
    {
        return 1;
    }

    /** @return list<int> */
    public function refined(): array
    {
        return [];
    }

    /** @return int */
    public function documented()
    {
        return 1;
    }

    public function self(): static
    {
        return $this;
    }
}

function nativeLength(string $text): int
{
    return strlen($text);
}

function read(Holder $holder): void
{
    $native = $holder->native;
    $refined = $holder->refined;
    $documented = $holder->documented;
    $shared = Holder::$shared;
    $returned = $holder->native();
    $list = $holder->refined();
    $docReturned = $holder->documented();
    $self = $holder->self();
    $length = nativeLength('abc');
    $holder->native = 5;
    $narrowed = $holder->native;
}
