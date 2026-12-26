<?php

namespace App\CallbacksToUntyped;

/** @param callable(string, string): bool $open */
function opened(callable $open): void
{
    \session_set_save_handler($open, '\is_string', '\is_string', '\is_string', '\is_string', '\is_string');
}

function kept($callback): void
{
    echo \gettype($callback);
}

function number(int $callback): void
{
    echo $callback;
}

/** @param callable(string): bool $callback */
function passed(callable $callback): void
{
    kept($callback);
    number($callback);
}
