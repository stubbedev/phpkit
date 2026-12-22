<?php

namespace App\Overrides;

interface Reads
{
    /** @phpstan-pure */
    public function read(): int;

    /**
     * @param callable(int): int $map
     * @pure-unless-callable-is-impure $map
     */
    public function mapped(callable $map): int;

    /** @phpstan-pure-unless-parameter-passed $left */
    public function counted(int &$left = 0): int;

    public function free(): int;
}

abstract class Base implements Reads
{
    /** @phpstan-impure */
    public function read(): int
    {
        return rand();
    }

    /** @phpstan-pure */
    public function both(): int
    {
        return 1;
    }

    /** @phpstan-pure */
    private function hidden(): int
    {
        return 1;
    }

    /** @phpstan-pure */
    public static function made(): int
    {
        return 1;
    }

    /** @phpstan-pure */
    public function __construct()
    {
    }
}

final class Child extends Base
{
    /** @phpstan-impure */
    public function __construct()
    {
        echo 1;
    }

    /** @phpstan-impure */
    public function mapped(callable $map): int
    {
        return rand() + $map(1);
    }

    /** @phpstan-impure */
    public function counted(int &$left = 0): int
    {
        return $left = rand();
    }

    /** @phpstan-impure */
    public function free(): int
    {
        return rand();
    }

    /** @phpstan-impure */
    public function both(): int
    {
        return rand();
    }

    /** @phpstan-impure */
    public function hidden(): int
    {
        return rand();
    }

    /** @phpstan-impure */
    public static function made(): int
    {
        return rand();
    }

    public function read(): int
    {
        return rand();
    }
}

/** @phpstan-all-methods-impure */
final class Loud extends Base
{
    public function __construct()
    {
        parent::__construct();
    }

    public function mapped(callable $map): int
    {
        return rand();
    }

    public function counted(int &$left = 0): int
    {
        return $left = rand();
    }

    public function free(): int
    {
        return rand();
    }

    public function both(): int
    {
        return rand();
    }
}

final class Named implements \Countable, \JsonSerializable
{
    /** @phpstan-impure */
    public function count(): int
    {
        return rand(1, 2);
    }

    /** @phpstan-impure */
    public function jsonSerialize(): int
    {
        return rand();
    }
}

final class Failure extends \Exception
{
    /** @phpstan-impure */
    public function __construct()
    {
        parent::__construct();
        echo 1;
    }
}

final class Items extends \ArrayObject
{
    /** @phpstan-impure */
    public function count(): int
    {
        return rand(1, 2);
    }
}
