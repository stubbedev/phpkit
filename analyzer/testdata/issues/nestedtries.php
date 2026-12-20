<?php

namespace App\NestedTries;

final class Denied extends \RuntimeException
{
}

/** @throws \Exception */
function tagged(): void
{
    throw new \Exception('tagged');
}

function implicitThenException(): void
{
    try {
        try {
            tagged();
            unknown();
        } catch (\Exception $e) {
        }
    } catch (\Exception $e) {
    } catch (\Error $e) {
    }
}

function implicitThenRuntime(): void
{
    try {
        try {
            unknown();
        } catch (\RuntimeException $e) {
        }
    } catch (\RuntimeException $e) {
    } catch (\LogicException $e) {
    }
}

function subclassCaught(\Exception $thrown): void
{
    try {
        try {
            throw $thrown;
        } catch (\RuntimeException $e) {
        }
    } catch (\RuntimeException $e) {
    } catch (\Exception $e) {
    }
}

function taggedResidual(): void
{
    try {
        try {
            tagged();
        } catch (\Exception $e) {
        }
    } catch (\Exception $e) {
    } catch (\Throwable $e) {
    }
}

function directCaught(): void
{
    try {
        try {
            throw new Denied('denied');
        } catch (Denied $e) {
        }
    } catch (\Throwable $e) {
    }
}

function rethrown(): void
{
    try {
        try {
            throw new Denied('denied');
        } catch (Denied $e) {
            throw new \LogicException('logic');
        }
    } catch (Denied $e) {
    } catch (\LogicException $e) {
    }
}

/** @throws \Exception */
function caughtInside(): void
{
    try {
        unknown();
    } catch (\Exception $e) {
    }
}

/** @throws \Error */
function errorsEscape(): void
{
    try {
        unknown();
    } catch (\Exception $e) {
    }
}

function unknown(): void
{
}
