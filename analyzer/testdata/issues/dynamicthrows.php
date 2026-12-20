<?php

namespace App\DynamicThrows;

final class Thrower
{
    /** @throws \RuntimeException */
    public function __construct()
    {
        throw new \RuntimeException();
    }
}

final class Quiet
{
}

class Open
{
}

/**
 * @param class-string<Thrower> $thrower
 * @param class-string<Quiet> $quiet
 * @param class-string<Open> $open
 * @param class-string<Thrower>|class-string<Quiet> $either
 */
function run(string $thrower, string $quiet, string $open, string $either): void
{
    try {
        new $thrower();
    } catch (\LogicException $e) {
    }
    try {
        new $thrower();
    } catch (\RuntimeException $e) {
    }
    try {
        new $quiet();
    } catch (\RuntimeException $e) {
    }
    try {
        new $open();
    } catch (\RuntimeException $e) {
    }
    try {
        new $either();
    } catch (\LogicException $e) {
    }
}
