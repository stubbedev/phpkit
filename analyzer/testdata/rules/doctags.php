<?php

namespace DocTags;

/** @var int */
class Misplaced
{
    /** @var int */
    public int $fine = 1;
    /** @var int */
    public const FINE = 1;
    private mixed $held = null;

    /** @var int */
    public function method(): void
    {
        /** @var int */
        $a = foreign();
        /** @var int $a */
        $a = foreign();
        /** @var int */
        $this->held = foreign();
        /** @var int */
        $list['x'] = foreign();
        /** @var array{int, int} */
        [$x, $y] = foreign();
        /** @var array{int} */
        [$x] = foreign();
        /** @var int $x
         * @var int $y */
        [$x, $y] = foreign();
        /** @var int
         * @var string $q */
        $z = foreign();
        /** @var int */
        $a .= foreign();
        /** @var int */
        foreach (foreign() as $item) {
        }
        /** @var int */
        foreach ([1] as $item) {
        }
        /** @var int */
        foreach ([1] as $key => $item) {
        }
        /** @var int */
        static $s = 1;
        /** @var int */
        static $s2 = 1, $s3 = 2;
        /** @var int */
        global $g;
        /** @var int */
        global $g1, $g2;
        /** @var int */
        echo $a;
        /** @var int */
        foreign();
        /** @var int */
        if ($a) {
        }
        /** @var int */
        while ($a) {
        }
        /** @var int */
        $a++;
        /** @var \Exception */
        throw foreign();
    }

    /** @return int */
    public function returns(): mixed
    {
        /** @var int */
        return foreign();
    }

    /** a variable name is not a tag */
    public function plain(): void
    {
        /** @var int */
        return;
    }
}

/** @var int */
interface MisplacedInterface
{
}

/** @var int */
trait MisplacedTrait
{
}

/** @var int */
enum MisplacedEnum
{
}

/** @var int */
function foreign(): mixed
{
    /** @var int */
    function nested(): void
    {
    }

    return 1;
}

final class Last
{
}

/**
 * @template T
 * @template Alias
 * @phpstan-type Alias int
 * @phpstan-require-extends Last
 * @mixin int
 */
class Shadowed
{
    /**
     * @template T
     * @template U
     * @template V of U
     * @param V $v
     * @return T
     */
    public function shadow($v)
    {
        throw new \Exception();
    }

    /**
     * @template W
     * @param class-string<W> $w
     * @return ($w is string ? W : T)
     */
    public static function named(string $w): mixed
    {
        return null;
    }

    /**
     * @template X
     * @return ($w is X ? int : string)
     */
    public static function conditional(string $w): mixed
    {
        return null;
    }

    /**
     * @template Y
     * @param callable(Y): void $f
     */
    public function callback(callable $f): void
    {
    }
}

/**
 * @template R
 * @return R
 */
function undetermined()
{
}

/** @phpstan-require-extends Last */
trait RequiresFinal
{
}

/**
 * @phpstan-require-extends \Countable
 * @phpstan-require-extends Shadowed
 */
trait RequiresTwo
{
}

/** @phpstan-require-extends MisplacedEnum */
interface RequiresEnum
{
}

/** @phpstan-require-implements Shadowed */
trait RequiresClass
{
}

/** @phpstan-require-implements \Countable */
interface RequiresOnInterface
{
}

/** @phpstan-sealed Last */
trait SealedTrait
{
}

/** @phpstan-sealed Last */
enum SealedEnum
{
}

/** @mixin Shadowed<int, int> */
class MixesObject
{
}

/**
 * @template M
 * @mixin M
 */
class MixesTemplate
{
}
