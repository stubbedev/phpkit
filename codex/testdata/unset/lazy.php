<?php

namespace Unsetting;

class Held
{
    public int $size = 1;
    public int $length = 1;
    public int $kept = 1;
}

class Lazy extends Held
{
    public function __construct() { unset($this->size); }
}

trait Asked
{
    public function __GET(string $name): int { return 1; }
}

trait Passed
{
    use Asked;
}

class Proxy extends Lazy
{
    use Passed;

    public function drop(Held $held): void { unset($held->length); }
}

class Bare
{
}

class Alone
{
    public function __isset(string $name): bool { return true; }
}
