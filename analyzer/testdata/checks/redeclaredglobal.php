<?php

function ready(): void
{
    function assert(): void {}
}

if (PHP_OS === 'x') {
    function __Autoload(): void {}
}

final class Loader
{
    public function __autoload(): void {}

    public function assert(): void {}
}
