<?php

namespace DocTags;

trait Tr
{
}

interface Existing
{
}

/**
 * @mixin Tr
 */
class MixesTrait
{
    /** @phpstan-self-out self<Tr> */
    public function a(): void
    {
    }

    /** @phpstan-self-out Tr */
    public function b(): void
    {
    }

    /** @phpstan-self-out int */
    public function c(): void
    {
    }

    /** @phpstan-self-out static */
    public function d(): void
    {
    }

    /** @phpstan-self-out self */
    public function e(): void
    {
    }

    /** @phpstan-self-out Existing */
    public function f(): void
    {
    }

    /** @phpstan-self-out self&Existing */
    public function g(): void
    {
    }

    /** @phpstan-self-out \stdClass */
    public function h(): void
    {
    }

    /** @phpstan-this-out \stdClass */
    public function i(): void
    {
    }

    /** @phpstan-self-out ChildMixes */
    public function j(): void
    {
    }

    /** @phpstan-unknown foo */
    public function k(): void
    {
    }

    /** @phpstan-parm int $a */
    public function l(int $a): void
    {
        /** @phpstan-foo */
        $a = 1;
        /** @phpstan-foo */
        echo $a;
        /** @phpstan-ignore-line */
        if ($a) {
        }
        /** @phpstan-ignore */
        $b = 2;
        /** @phpstan-bar */
        if ($b) {
        }
    }

    /** @phpstan-prop */
    public int $prop = 1;

    /** @phpstan-konst */
    public const FOO = 1;
}

class ChildMixes extends MixesTrait
{
}

/**
 * @template T
 */
class Box
{
    /**
     * @template U
     * @param U $value
     * @phpstan-self-out self<U>
     */
    public function set(mixed $value): void
    {
    }

    /**
     * @phpstan-self-out Box<int>
     */
    public function ints(): void
    {
    }
}

function vars(mixed $x): void
{
    /** @var Tr $x */
    echo $x;
    /** @var Tr $y */
    $y = $x;
    /** @var array<Tr> $z */
    $z = $x;
}

/** @phpstan-nonsense */
class Nonsense
{
}

/** @phpstan-nonsense2 */
function nonsense(): void
{
}

/**
 * @template Existing
 */
class TemplateExisting
{
}

/**
 * @template T of Tr
 */
class TemplateTrait
{
}

/**
 * @template \stdClass
 * @template stdClass
 * @template Tr of int
 */
function templates(): void
{
}

/**
 * @template T of object
 */
interface GenericInterface
{
}

/**
 * @implements GenericInterface<Tr>
 */
class ImplementsTrait implements GenericInterface
{
}

/**
 * @param-closure-this \stdClass $a
 * @param-closure-this \stdClass $b
 * @param-closure-this int $c
 * @param-closure-this Tr $d
 * @param-closure-this \stdClass $e
 * @param-closure-this \stdClass $f
 * @param-closure-this \stdClass $missing
 */
function closureThis(\Closure $a, int $b, \Closure $c, \Closure $d, callable $e, ?\Closure $f): void
{
}

/**
 * @param-immediately-invoked-callable $a
 * @param-immediately-invoked-callable $b
 * @param-later-invoked-callable $c
 * @param-later-invoked-callable $d
 * @param-later-invoked-callable $e
 * @param-later-invoked-callable $f
 * @param int $f
 * @param-later-invoked-callable $missing
 */
function invoked(callable $a, int $b, \Closure $c, \DateTime $d, string $e, $f, ?int $g): void
{
}

class Methods
{
    /**
     * @param-later-invoked-callable $a
     */
    public function invoked(int $a): void
    {
    }

    /**
     * @param-closure-this \stdClass $a
     */
    public function closureThis(int $a): void
    {
    }
}
