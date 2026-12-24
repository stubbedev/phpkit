<?php
namespace Templateclassnew;
use function PHPStan\dumpType;

/**
 * @template TException of \Throwable
 * @template TValue of TException|class-string<TException>|string
 * @param TValue $exception
 */
function raise($exception): never
{
    if (is_string($exception) && class_exists($exception)) {
        $exception = new $exception();
    }
    throw is_string($exception) ? new \RuntimeException($exception) : $exception;
}

/**
 * @template T of \Exception
 * @param class-string<T> $class
 */
function made(string $class): void
{
    dumpType(new $class());
}
