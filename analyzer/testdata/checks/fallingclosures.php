<?php

namespace Checks\FallingClosures;

/** @param callable(int): bool $test */
function tested(callable $test): void {}

/** @param callable(int): (bool|null) $test */
function answered(callable $test): void {}

function calls(int $limit): void
{
    $falling = function (int $value) use ($limit) {
        if ($value > $limit) {
            return true;
        }
    };
    tested($falling);
    answered($falling);
    if ($falling(1) === null) {
        echo $limit;
    }
    tested(function (int $value) use ($limit) {
        if ($value > $limit) {
            return true;
        }

        return false;
    });
    tested(function (int $value) use ($limit) {
        if ($value > $limit) {
            return true;
        }

        throw new \LogicException();
    });
}
