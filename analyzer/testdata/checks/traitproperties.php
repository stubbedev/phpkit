<?php

namespace Checks\TraitProperties;

const FIVE = 5;

trait Settings
{
    public int $limit = 5;
    public $loose;
    protected ?string $name = null;
    public static array $all = [];
    public readonly int $id;
    public int $hooked {
        get => 1;
    }
}

final class Same
{
    use Settings;

    public int $limit = FIVE;
    public $loose = null;
    protected null|string $name = null;
    public static array $all = [];
    public readonly int $id;
}

final class Different
{
    use Settings;

    public int $limit = 6;
    public $loose = 1;
    protected ?string $name;
    public array $all = [];
    public int $id;
    public int $hooked;
}

final class Retyped
{
    use Settings;

    public int|string $limit = 5;
    public ?int $loose = null;
    public ?string $name = null;
}

trait Others
{
    public int $limit = 7;
    public $free = 1;
}

final class Both
{
    use Settings;
    use Others;
}

trait Nested
{
    use Others;
}

final class ThroughNested
{
    use Others, Nested;

    public $free = 1.0;
}

class Base
{
    public $loose = 5;
    public int $limit = 9;
}

final class Inherits extends Base
{
    use Settings;
}
