<?php

namespace Ext;

function has(string $name): bool
{
    return $name !== '';
}

function need(string $name): void
{
}

function checks(Container $container): void
{
    $container->make(Widget::class)->spin();
    need('a');
    if (has('b')) {
        need('b');
    }
    if (!has('c')) {
        return;
    }
    need('c');
    need('b');
}

class Legacy
{
    public function legacyRun(): void
    {
    }

    public function current(): void
    {
    }
}

function legacyHelper(): void
{
}
