<?php

namespace App\ThrowUnknown;

function created(): void
{
    throw new Missing('x');
}

function rethrown(): void
{
    try {
        created();
    } catch (MissingFirst|MissingSecond $e) {
        throw $e;
    }
}

function guarded(): void
{
    if (class_exists(Missing::class)) {
        throw new Missing('x');
    }
}

/** @param Missing|\stdClass $e */
function mixedWithInvalid($e): void
{
    throw $e;
}
