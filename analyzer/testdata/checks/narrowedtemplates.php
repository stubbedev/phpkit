<?php
namespace NarrowedTemplates;

function countable(\Countable $given): void {}

/** @param array<int> $given */
function numbers($given): void {}

/** @param array<string> $given */
function texts($given): void {}

/** @param array{int, string} $given */
function numbered($given): void {}

/** @param list<string|object> $given */
function pair($given): void {}

/** @param callable(): int $given */
function counts($given): void {}

/** @param string $given */
function text($given): void {}

/** @param int<0, 5> $given */
function small($given): void {}

/** @param non-empty-string $given */
function filled($given): void {}

function closure(\Closure $given): void {}

/**
 * @template T
 * @param T $given
 */
function untested($given): void
{
    countable($given);
    text($given);
    numbers($given);
}

/**
 * @template T
 * @param T $given
 */
function object($given): void
{
    if ($given instanceof \ArrayObject) {
        countable($given);
        text($given);
        numbers($given);
    }
    if ($given instanceof \SplObjectStorage || $given instanceof \stdClass) {
        countable($given);
    }
    if (is_object($given)) {
        countable($given);
        text($given);
    }
}

/**
 * @template T
 * @param T $given
 */
function scalar($given): void
{
    if (is_int($given)) {
        small($given);
        text($given);
    }
    if (is_string($given)) {
        filled($given);
        text($given);
        numbers($given);
    }
    if (is_array($given)) {
        numbers($given);
        text($given);
    }
}

/**
 * @template T
 * @template O of object
 * @template N of string|array
 * @param T $given
 * @param O $object
 * @param N $name
 */
function called($given, $object, $name): void
{
    if (is_callable($given)) {
        countable($given);
        text($given);
        numbers($given);
        closure($given);
    }
    if (is_callable($object)) {
        countable($object);
        text($object);
        closure($object);
        counts($object);
    }
    if (is_callable($name)) {
        countable($name);
        text($name);
        closure($name);
        counts($name);
    }
}

function anyCallable(callable $given): void
{
    countable($given);
    numbers($given);
    texts($given);
    numbered($given);
    pair($given);
    if (is_array($given)) {
        numbers($given);
        texts($given);
        numbered($given);
        pair($given);
    }
}

/**
 * @template P of \Countable
 * @template T
 * @param T|P $given
 * @return ($given is \Countable ? P : \ArrayObject<int, T>)
 */
function wrapped($given)
{
    if ($given instanceof \Countable) {
        return $given;
    }

    return new \ArrayObject([$given]);
}

