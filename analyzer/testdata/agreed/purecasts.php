<?php
namespace Agreed\Purecasts;
class Ax {
    /** @phpstan-pure */
    protected static function v(mixed $value): string {
        if (\is_object($value)) { return \get_class($value); }
        \Agreed\shown($value);
        return (string) $value;
    }
    /** @phpstan-pure */
    protected static function v2(mixed $value): string {
        if (\is_object($value)) { if ($value instanceof \DateTime) { return 'a'; } return \get_class($value); }
        return (string) $value;
    }
    /** @phpstan-pure */
    protected static function v3(mixed $value): string { return (string) $value; }
    /** @phpstan-pure */
    protected static function v4(mixed $value): string {
        if (\is_array($value) || \is_object($value) || is_resource($value)) { return ''; }
        \Agreed\shown($value);
        return (string) $value;
    }
    /** @phpstan-pure */
    protected static function v5(\Stringable|int $value): string { return (string) $value; }
}
