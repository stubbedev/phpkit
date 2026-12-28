<?php

declare(strict_types=1);

namespace NullDefaults;

class Counted
{
    /** @var int|null */
    public $count;

    public function __construct()
    {
        $this->count = 1;
    }
}

final class Wrapper extends Counted
{
    /** @var string */
    public $text = null;

    /** @var Counted */
    private static $shared = null;

    /** @var string|null */
    public $optional = null;

    /** @var mixed */
    public $any = null;

    /** @inheritdoc */
    public $count = null;

    /** @var int */
    public $size = 1;

    public ?string $native = null;

    public static function shared(): Counted
    {
        return self::$shared;
    }
}
