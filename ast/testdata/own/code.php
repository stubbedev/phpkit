<?php

function plain(bool $b)
{
    if ($b) {
        return 1;
    }
    $closure = function () {
        yield 'closure';
        return 2;
    };
    $arrow = fn() => yield 'arrow';
    function inner() { return 3; }
    class Inside { public function method() { return 4; } }
    try {
        return $closure;
    } finally {
        return;
    }
}

function constructing(): object
{
    $made = new class(yield 'argument') {
        public function __construct(public mixed $value) { }
        public function method(): iterable { yield 'method'; return 5; }
        public int $hook { get { return 6; } }
    };
    yield from $made->method();
    return $made;
}

function quiet(): void
{
    new class { public function method() { return 7; } };
}
