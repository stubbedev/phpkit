<?php
namespace Agreed\Latestaticconstants;
class Mime {
    const ALTERNATIVE = 'multipart/alternative';
    const MIXED = 'multipart/mixed';
    /** @param 'multipart/alternative'|'text/plain' $type */
    public function compared(string $type, string $any): string {
        if (static::ALTERNATIVE === $type) { \Agreed\shown(static::ALTERNATIVE); }
        \Agreed\shown(static::ALTERNATIVE);
        if (static::MIXED !== $any) { return static::MIXED; }
        return static::MIXED . static::ALTERNATIVE;
    }
    public function tested(): int {
        if (is_int(static::ALTERNATIVE)) { \Agreed\shown(static::ALTERNATIVE); return static::ALTERNATIVE; }
        return static::ALTERNATIVE;
    }
    public function named(): string { return static::class; }
    public function own(): void { \Agreed\shown(self::MIXED); }
}
class Other extends Mime { const ALTERNATIVE = 7; }
