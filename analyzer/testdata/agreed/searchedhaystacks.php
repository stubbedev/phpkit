<?php
namespace Agreed\Searchedhaystacks;
class Commands {
    /** @var array<string, mixed>|null */
    private ?array $caps = null;
    /** @var mixed */
    private static $kinds = ['bit' => 'BIT'];
    public function chosen(string $kind): string {
        if (in_array($kind, self::$kinds, true)) {
            \Agreed\shown(self::$kinds);
            return implode(' ', self::$kinds);
        }
        return self::$kinds;
    }
    /** @param array<int>|string $some */
    public function known(int $n, mixed $any, $some, ?array $maybe): void {
        if (in_array($n, $any)) { \Agreed\shown($any); }
        \Agreed\shown($any);
        if (in_array($n, $some, true)) { \Agreed\shown($some); \Agreed\shown($n); }
        if (!in_array($n, $any, true)) { \Agreed\shown($any); }
        if ($maybe !== null && in_array($n, $maybe, true)) { \Agreed\shown($maybe); }
    }
    public function login(string $type): bool {
        if ($this->caps === null || !array_key_exists('AUTH', $this->caps)) { return false; }
        if (!in_array($type, $this->caps['AUTH'], true)) { return false; }
        foreach ($this->caps['AUTH'] as $one) { \Agreed\shown($one); }
        return true;
    }
}
