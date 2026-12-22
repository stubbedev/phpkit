<?php

namespace Loose\CallableArrays;

class Actions
{
    public function run(): void
    {
    }

    private function hidden(): void
    {
    }

    public static function create(): void
    {
    }
}

function take(callable $c): void
{
}

/** @param 'run'|'nope' $method */
function sends(Actions $actions, ?Actions $maybe, string $method): void
{
    take([$actions, 'run']);
    take([$actions, 'hidden']);
    take([$actions, 'nope']);
    take([$maybe, 'run']);
    take([$actions, $method]);
    take([Actions::class, 'create']);
    take([Actions::class, 'run']);
    take([Actions::class, 'nope']);
}
