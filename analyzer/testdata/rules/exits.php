<?php

namespace Exits;

function a(): int
{
    try {
        return 1;
    } finally {
        return 2;
    }
}

function b(int $i): int
{
    try {
        if ($i > 1) {
            throw new \Exception('x');
        }
        return 1;
    } catch (\RuntimeException $e) {
        return 3;
    } catch (\Exception $e) {
        exit(1);
    } finally {
        if ($i > 2) {
            return 4;
        }
        throw new \LogicException('y');
    }
}

function c(int $i): int
{
    try {
        return 1;
    } finally {
        if ($i > 2) {
            return 4;
        }
    }
}

function d(): void
{
    while (true) {
        try {
            foreach ([1, 2] as $x) {
                if ($x > 1) {
                    break;
                }
                continue;
            }
            break;
        } finally {
            continue;
        }
    }
}

function e(): int
{
    try {
        try {
            return 1;
        } finally {
            echo 'x';
        }
    } finally {
        return 2;
    }
}

function f(): int
{
    try {
        $f = function (): int { return 5; };
        $f();
    } finally {
        return 2;
    }
}

function g(): int
{
    try {
        echo 'x';
    } finally {
        foreach ([1] as $x) {
            break;
        }
        return 2;
    }
}

function h(): int
{
    try {
        return 1;
    } finally {
        try {
            return 2;
        } finally {
            return 3;
        }
    }
}
