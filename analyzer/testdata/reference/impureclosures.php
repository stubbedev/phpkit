<?php
namespace ImpureClosures;

function untyped($given)
{
    return $given;
}

/** @param (callable(string): list<string>)|null $source */
function completes(?callable $source): void
{
    if ($source !== null) {
        var_dump($source('a'));
    }
}

/** @param array<mixed> $rows */
function joined(int $pick, array $rows): void
{
    if ($pick === 1) {
        $source = static fn () => 1;
    } else {
        $source = static function () {
            static $kept;

            return $kept;
        };
    }
    \PHPStan\dumpType($source);

    if ($pick === 2) {
        $source = static fn () => $rows;
    } else {
        $source = static function () {
            static $kept;

            return $kept ??= [untyped(1)];
        };
    }
    \PHPStan\dumpType($source);
    completes($source);

    if ($pick === 3) {
        $source = static fn () => 1;
    } else {
        $source = static fn () => untyped(1);
    }
    \PHPStan\dumpType($source);

    $written = 0;
    if ($pick === 4) {
        $source = static fn () => 1;
    } else {
        $source = static function () use (&$written) {
            $written++;

            return untyped(1);
        };
    }
    \PHPStan\dumpType($source);
    echo $written;
}
