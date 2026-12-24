<?php
namespace Templatevartags;

/**
 * @template TValue
 * @template TObj of object
 */
final class L
{
    /** @param TValue $key */
    public function a($key): void
    {
        /** @var int $key */
        echo $key;
    }

    /** @param TValue|string $key */
    public function b($key): void
    {
        /** @var string $key */
        echo $key;
    }

    /** @param TObj $key */
    public function c($key): void
    {
        /** @var \stdClass $key */
        echo 1;
    }

    /** @param TValue $key */
    public function d($key): void
    {
        /** @var int $v */
        $v = $key;
        echo $v;
    }
}

/** @template TValue */
final class Callables
{
    /** @param (callable(TValue): bool)|TValue|string $key */
    public function first($key): mixed
    {
        /** @var callable $key */
        return $key();
    }
}
