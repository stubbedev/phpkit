<?php

namespace App\DeadCatchBody;

final class Denied extends \RuntimeException
{
}

function work(): void
{
}

function rethrownFromDead(): void
{
    try {
        try {
            $value = 1;
        } catch (Denied $e) {
            throw new \LogicException('logic');
        }
    } catch (\LogicException $e) {
    }
}

function rethrownFromLive(): void
{
    try {
        try {
            throw new Denied('denied');
        } catch (Denied $e) {
            throw new \LogicException('logic');
        }
    } catch (\LogicException $e) {
    }
}

/** @throws \LogicException */
function declaredFromDead(): void
{
    try {
        $value = 1;
    } catch (Denied $e) {
        throw new \LogicException('logic');
    }
}

function implicitFromDead(): void
{
    try {
        try {
            $value = 1;
        } catch (Denied $e) {
            work();
        }
    } catch (\RuntimeException $e) {
    }
}
