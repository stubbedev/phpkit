<?php

namespace App\MethodThrows;

function declared(\PDO $pdo): void
{
    try {
        $pdo->commit();
    } catch (\LogicException $e) {
    }
}

function caught(\PDO $pdo): void
{
    try {
        $pdo->commit();
    } catch (\PDOException $e) {
    }
}

function undeclared(\PDO $pdo): void
{
    try {
        $pdo->quote('x');
    } catch (\LogicException $e) {
    }
}

function constructed(): void
{
    try {
        new \PDO('sqlite::memory:');
    } catch (\LogicException $e) {
    }
}

/** @param \ArrayIterator<int, string> $iterator */
function inherited(\ArrayIterator $iterator): void
{
    try {
        $iterator->seek(3);
    } catch (\LogicException $e) {
    }
}

function invoked(\ReflectionMethod $method): void
{
    try {
        $method->invoke(null);
    } catch (\LogicException $e) {
    }
}

/** @param \SplFixedArray<string> $array */
function stubbed(\SplFixedArray $array): mixed
{
    try {
        return $array->offsetGet(3);
    } catch (\LogicException $e) {
        return null;
    }
}
