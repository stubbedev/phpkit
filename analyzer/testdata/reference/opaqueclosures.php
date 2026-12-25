<?php
namespace OpaqueClosures;

/** @param array<string>|(\Closure(int): list<string>) $source */
function suggests(array|\Closure $source): void
{
    var_dump($source);
}

/** @param \Closure(int): int $source */
function counts(\Closure $source): void
{
    var_dump($source);
}

/** @param callable(int): mixed $source */
function calls(callable $source): void
{
    $source(1);
}

/**
 * @param array<string>|\Closure $documented
 * @param callable(int): int $typed
 */
function converted(callable $any, \Closure $closure, array|\Closure $documented, callable $typed, mixed $unknown): void
{
    suggests($any(...));
    counts($any(...));
    counts(\Closure::fromCallable($any));
    calls($any(...));
    counts($closure(...));
    counts(\Closure::fromCallable($closure));
    counts($typed(...));
    suggests(\is_callable($documented) ? $documented(...) : $documented);
    if (\is_callable($unknown)) {
        counts($unknown(...));
        counts(\Closure::fromCallable($unknown));
    }
    if (\is_array($unknown) && \is_callable($unknown, true)) {
        counts(\Closure::fromCallable($unknown));
    }
    \PHPStan\dumpType(\Closure::fromCallable($unknown));
    \PHPStan\dumpType($any(...)(1));
}
