<?php

namespace Checks\PropertyConditions;

class Request
{
    public ?\Closure $callback = null;

    /** @var string */
    public $untyped = '';

    /** @var int<1, 5> */
    public int $tries = 1;

    private static ?Request $shared = null;

    public function __construct(public readonly \stdClass $options)
    {
    }

    public function operands(): void
    {
        if ($this->options && $this->callback) {
            echo 1;
        }
        if ($this->callback && ($this->callback === null || $this->tries > 3)) {
            echo 2;
        }
    }

    public function comparisons(): void
    {
        if ($this->untyped === null || $this->untyped === 1) {
            echo 1;
        }
        if ($this->tries > 0) {
            echo 2;
        }
        if ($this->options instanceof \stdClass) {
            echo 3;
        }
        if (null !== $this->options) {
            echo 4;
        }
    }

    public function assigned(): void
    {
        $this->callback = null;
        if ($this->callback) {
            echo 1;
        }
        $this->refresh();
        if ($this->callback) {
            echo 2;
        }
    }

    public static function shared(): Request
    {
        if (self::$shared === null) {
            self::$shared = new Request(new \stdClass());
        }
        if (self::$shared) {
            return self::$shared;
        }
    }

    private function refresh(): void
    {
        $this->callback = strlen(...);
    }
}
