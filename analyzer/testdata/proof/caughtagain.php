<?php

declare(strict_types=1);

namespace CaughtAgain;

function sameCallInCatch(int $times): string
{
    try {
        return str_repeat('a', $times);
    } catch (\ValueError) {
        return str_repeat('b', $times);
    }
}

function parentCaught(int $by, int $times): string
{
    try {
        return (string) intdiv(8, $by);
    } catch (\Error) {
        return str_repeat('b', $times);
    }
}

function inEarlierCatch(int $by, int $times): string
{
    try {
        return str_repeat((string) intdiv(8, $by), $times);
    } catch (\ArithmeticError) {
        return str_repeat('b', $times);
    } catch (\ValueError) {
        return '';
    }
}

function inFinally(int $times): void
{
    try {
        echo 'a';
    } catch (\ValueError) {
        echo 'b';
    } finally {
        echo str_repeat('c', $times);
    }
}

function caughtOutside(int $times): string
{
    try {
        try {
            return str_repeat('a', $times);
        } catch (\ValueError) {
            return str_repeat('b', $times);
        }
    } catch (\ValueError) {
        return '';
    }
}

function caughtWithin(int $times): string
{
    try {
        return str_repeat('a', $times);
    } catch (\ValueError) {
        try {
            return str_repeat('b', $times);
        } catch (\ValueError) {
            return '';
        }
    }
}

function inClosure(int $times): \Closure
{
    try {
        return static fn (): string => str_repeat('a', $times);
    } catch (\ValueError) {
        return static fn (): string => '';
    }
}

/** @throws \ValueError */
function declared(int $times): string
{
    try {
        return str_repeat('a', $times);
    } catch (\ValueError) {
        return str_repeat('b', $times);
    }
}

function safeInCatch(int $times): string
{
    try {
        return str_repeat('a', $times);
    } catch (\ValueError) {
        return str_repeat('b', 2);
    }
}
