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
