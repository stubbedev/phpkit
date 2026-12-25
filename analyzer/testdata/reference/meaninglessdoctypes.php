<?php

namespace MeaninglessDocTypes;

class Known
{
    const A = 1;
    const B = 'x';
}

/** @param Known::NOPE $x */
function missingConstant($x): void { var_dump($x); }

/** @param Known::NOPE|null $x */
function missingConstantOrNull($x): void { var_dump($x); }

/** @param Known::NOPE $x */
function nativeBeside(int $x): void { var_dump($x); }

/** @param value-of<int> $x */
function valueOfInt($x): void { var_dump($x); }

/** @param value-of<int>|null $x */
function valueOfIntOrNull($x): void { var_dump($x); }

/** @param int-mask-of<Known::B> $x */
function maskOfString($x): void { var_dump($x); }

/** @param array{a: int}['b'] $x */
function missingOffset($x): void { var_dump($x); }

/** @param Known::* $x */
function anyConstant($x): void { var_dump($x); }

/** @param Known::A $x */
function heldConstant($x): void { var_dump($x); }

/** @param int-mask<1, 2> $x */
function mask($x): void { var_dump($x); }

/** @param string&int $x */
function contradiction($x): void { var_dump($x); }

/**
 * @template T of array<mixed>
 * @param key-of<T> $x
 * @param T $y
 */
function ofTemplate($x, $y): void { var_dump($x, $y); }

class Members
{
    /** @var Known::NOPE */
    public $a;

    /** @var value-of<int> */
    public $b;

    /** @var Known::A */
    public $c = 1;

    /** @return key-of<int> */
    public function returned() { throw new \LogicException(); }

    /** @return Known::NOPE */
    public function returnedConstant() { throw new \LogicException(); }

    /** @return static::NOPE */
    public function heldBySubclass() { throw new \LogicException(); }

    /** @return Known::NOPE */
    public function nativeBeside(): int { throw new \LogicException(); }
}
