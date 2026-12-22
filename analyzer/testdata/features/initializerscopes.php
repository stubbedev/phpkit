<?php

namespace Features\InitializerScopes;

const TOP_UNKNOWN = MISSING;
const TOP_MAGIC = __FUNCTION__ . __CLASS__;

trait Magic
{
    public string $inTrait = __TRAIT__ . __CLASS__;
    public string $fn = __FUNCTION__;
    /** @var array<string, string> */
    public array $deep = ['k' => __METHOD__];

    public function defaults(string $d = __METHOD__, int $u = self::ABSENT, int $s = self::SIZE): string
    {
        return $d;
    }
}

class UsesMagic
{
    use Magic;

    const SIZE = 4;
    const UNKNOWN = self::NOPE;
    const MISSING_CLASS = Absent::X;
    const DEEP = ['k' => [__FUNCTION__]];
    public int $missing = NOT_DEFINED;
    public string $trait = __TRAIT__;

    public function closures(): void
    {
        $f = function (string $m = __METHOD__, string $t = __TRAIT__): void {};
        $g = fn (string $m = __FUNCTION__, string $c = __CLASS__) => $m;
    }
}

$top = function (string $m = __METHOD__, string $c = __CLASS__): void {};
