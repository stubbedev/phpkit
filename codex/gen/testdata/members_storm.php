<?php

use JetBrains\PhpStorm\Internal\LanguageLevelTypeAware;
use JetBrains\PhpStorm\Internal\PhpStormStubsElementAvailable;

class Interval
{
    public const INHERITED = 1;
    public const PROMISED = 1;
    /** @since 8.2 Introduced with periods */
    public const LATER = 2;
    /** @removed 8.0 */
    public const EARLIER = 3;
    private const HIDDEN = 4;

    public $declared;
    public $inherited;
    /** @var int|false */
    public $days;
    /**
     * @since 5.3.0
     */
    #[LanguageLevelTypeAware(['8.1' => 'float'], default: '')]
    public $fraction;
    /**
     * @var bool
     * @since 8.2
     */
    protected bool $later;
    #[PhpStormStubsElementAvailable(to: '7.4')]
    public $earlier;
    private $hidden;

    /** @since 8.2 */
    public function method() {}

    #[\JetBrains\PhpStorm\Deprecated('use method() instead', since: '8.5')]
    public function retired() {}

    /** @deprecated 8.5 */
    public const RETIRED = 5;
}

enum Side: string
{
    public string $name;
    public string $value;
}

interface UnitEnum
{
    public string $name;
}

class Absent
{
    public $property;
}
