<?php
class UnknownValues {
    private int $i = 0;
    private string|\Closure|null $u = null;
    private static array $off = [];
    private static array $table = [];
    /** @param array<string, int> $a */
    function written(mixed $m, array $a, int $n): int {
        $this->i = $m;
        $this->i |= $m;
        $x = $m * 2;
        echo $a[$x];
        $this->written($x, $a, $x);
        return $x;
    }
    /** @param int $r */
    function references(&$r, mixed $m, array &$z): void { $r = $m; $z += $m; }
    function converted(mixed $m): void {
        echo (int) $m, 'b'; echo (float) $m, 'b'; echo (string) $m, 'b';
        echo "a $m";
    }
    function tested(mixed $m, UnknownValues $o): void {
        echo isset($m['a']['b']);
        echo empty($m['a']);
        echo isset(self::$off[$m['q']]);
        echo $m['a'] ?? 1;
    }
    function steps(string $f, int $s): int {
        $fo = self::$off[$f] ?? 0;
        $l = $s + $fo;
        ++$fo;
        $s += self::$off[$f];
        return 1 + $fo;
    }
    function statics(string $k): void {
        static $names = [];
        $names[$k] = true;
        static $shape = ['a' => 0];
        foreach ($shape as $n => $i) { echo $n, $i; }
        /** @var array<string, int> */
        static $known = [];
        foreach ($known as $n => $i) { echo $n, $i; }
        static $filled = null;
        if (null === $filled) { $filled = ['a' => 1]; }
        echo isset($filled[$k]) ? $filled[$k] : 'b';
    }
    /** @param array{a: string}|list<string> $u
     * @param array{a: string}|null $n */
    function arrays(array $u, ?array $n): void {
        if (!$u) { echo 1; }
        if (!$n) { echo 1; }
    }
    function called(): void {
        if (!$this->u instanceof \Closure || $this->u = ($this->u)()) { echo 'a' . $this->u; }
    }
    function groups(string $t): void {
        echo preg_replace_callback('/(a)(b)?/', static function (array $n): string { return 'a' . $n[2]; }, $t);
    }
    /** @template I
     * @template R
     * @param callable(I|R, int): R $c
     * @param I $i
     * @return I|R */
    function reduced(callable $c, $i) { $x = $i + 1; echo $x; return $i; }
    function reduces(): void {
        $c = $this->reduced(fn ($count, $sent) => $count + $sent, 0);
        echo $c;
    }
    function required(): int {
        self::$table ??= require __DIR__ . '/table.php';
        return \count(self::$table);
    }
    function passed(mixed $m): void {
        $names = $this->names($m)[0] ?? $m;
        echo $names;
    }
    /** @return list<string> */
    function names(string $n): array { return [$n]; }
    /** @param array<int, int> $a */
    function keys(mixed $m, array $raw, array $a, int $i, bool $b): void {
        if ($b) { $k = $i; } else { $k = $m; }
        echo $raw[$k];
        echo $raw[$k] ?? 1;
        if (!\is_string($m)) { echo 'b'; }
        echo $raw[$m];
        $a['c'] = $m;
        $m['a'] ??= 1;
        $m['a'] ??= 2;
        $raw['a']['b'] .= 'c';
    }
    function lost(mixed $m): void {
        $x = \Nope\Unknown::a($m['a'], "a $m");
        echo $m['b'];
    }
}
trait UnknownReturns {
    function a(mixed $m): int { return $m; }
    function b(mixed $m): int { return 'a'; }
}
class ReturnsUnknown { use UnknownReturns; }
