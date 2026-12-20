<?php

namespace App\MultiCatch;

final class Denied extends \RuntimeException
{
}

/** @throws \Exception */
function tagged(): void
{
    throw new \Exception('tagged');
}

function work(): void
{
}

function thrownBeside(): void
{
    try {
        throw new Denied('denied');
    } catch (\Throwable | Denied $e) {
    }
}

function implicitBeside(): void
{
    try {
        work();
    } catch (Denied | \Throwable $e) {
    }
}

function nothingThrown(): void
{
    try {
        $value = 1;
    } catch (\Throwable | Denied $e) {
    }
}

function taggedBeside(): void
{
    try {
        tagged();
    } catch (\Exception $e) {
    } catch (\Throwable | Denied $e) {
    }
}

function errorBeside(): void
{
    try {
        throw new Denied('denied');
    } catch (\LogicException $e) {
    } catch (\Error | \Throwable $e) {
    }
}

function caughtAllBefore(): void
{
    try {
        tagged();
    } catch (\Throwable $e) {
    } catch (\Throwable | Denied $e) {
    }
}
