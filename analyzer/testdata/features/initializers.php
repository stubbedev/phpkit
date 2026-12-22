<?php

namespace Features\Initializers;

use function PHPStan\dumpType;

class Logger
{
    public function __construct(public string $name = 'x')
    {
    }
}

class Uses
{

    public function __construct(private Logger $logger = new Logger('a'))
    {
        dumpType($this->logger);
    }

    public function f(Logger $l = new Logger(5), Logger $m = new Missing()): void
    {
        static $s = new Logger();
        dumpType($s);
        dumpType($l);
    }
}

const GLOBAL_LOGGER = new Logger();

#[\Attribute]
class Attr
{
    public function __construct(public Logger $l)
    {
    }
}

#[Attr(new Logger())]
class Attributed
{
}

#[Attr(5)]
class AttributedWrong
{
}

abstract class Abs
{
}

function types(): void
{
    dumpType(GLOBAL_LOGGER);
}

define('SET_AT_RUNTIME', sprintf('%d', random_int(1, 9)));

function runtime(object $h, string $name, array $keys, mixed $key): void
{
    dumpType(SET_AT_RUNTIME);
    dumpType($h->{$name});
    dumpType($$name);
    dumpType(${'missing'});
    $keys[$key] = 1;
    dumpType($keys);
}

class MagicNames
{
    public function f(): void
    {
        if (!__FUNCTION__) { echo 1; }
        if (!__METHOD__) { echo 1; }
        if (__DIR__) { echo 1; }
        dumpType(__FUNCTION__);
        dumpType(__METHOD__);
    }
}

const LOGGER = Logger::class;

function parenthesized($a = new (Logger)): void
{
    dumpType(new (LOGGER));
    dumpType(new (Logger::class));
    new (Logger)();
    echo $a instanceof (LOGGER);
}
