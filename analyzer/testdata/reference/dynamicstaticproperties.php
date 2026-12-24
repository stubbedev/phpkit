<?php
namespace DynamicStaticProperties;
class D {
    /** @var array<string, int> */
    private static array $a = [];
    /** @var array<string, array<string, string>> */
    private static array $b = [];
    private static ?string $s = null;
    private static int $i = 0;
    /** @param 'a'|'b' $either */
    function reads(string $class, string $either, string $any): void {
        foreach (['a', 'b'] as $n) {
            \PHPStan\dumpType(self::${$n});
            \PHPStan\dumpType(self::${$n}[$class]);
        }
        $k = 's';
        \PHPStan\dumpType(self::${$k});
        \PHPStan\dumpType(self::${$any});
        echo self::${$any}['q'];
        $z = 'zip';
        \PHPStan\dumpType(self::${$z});
        \PHPStan\dumpType(self::${$either});
    }
    /** @param 'a'|'b' $either */
    function writes(string $class, string $either): void {
        $k = 's';
        self::${$k} = 1;
        self::${$either} = 1;
        $n = 'a';
        self::${$n}[$class] = 1;
        self::${$n}[$class] = 'x';
        $z = 'zip';
        self::${$z} = 1;
    }
    function forgets(string $any): void {
        $n = 'i';
        self::$i = 0;
        self::${$n} = 5;
        if (self::$i === 0) { echo 1; }
        self::$i = 0;
        self::${$any} = 5;
        if (self::$i === 0) { echo 1; }
        self::$i = 0;
        self::${$n}++;
        if (self::$i === 0) { echo 1; }
        self::$i = 0;
        $r = &self::${$n};
        $r = 4;
        if (self::$i === 0) { echo 1; }
        self::$i = 0;
        preg_match('/a/', 'b', self::${$n});
        if (self::$i === 0) { echo 1; }
        self::$a = [];
        self::${$any}[] = 1;
        if (self::$a === []) { echo 1; }
        self::$a = ['q' => 1];
        unset(self::${$any}['q']);
        if (self::$a !== []) { echo 1; }
    }
}

final class Chosen {
    /** @var array<string, mixed> */
    private static array $a = [];
    /** @var array<string, mixed> */
    private static array $b = [];
    /** @param 'a'|'b' $p */
    function known(string $p, string $k): void {
        if (isset(self::${$p}[$k])) { \PHPStan\dumpType(self::${$p}[$k]); }
        if (isset(self::$$p[$k])) { \PHPStan\dumpType(self::$$p[$k]); }
    }
    /** @param 'a'|'b' $p */
    function renamed(string $p, string $k): void {
        if (!\is_string(self::${$p}[$k])) { return; }
        \PHPStan\dumpType(self::${$p}[$k]);
        $p = $k === 'q' ? 'b' : 'a';
        \PHPStan\dumpType(self::${$p}[$k]);
    }
    /** @param 'a'|'b' $p */
    function written(string $p, string $k, int $i): void {
        if (!\is_string(self::${$p}[$k])) { return; }
        self::$b[$k] = $i;
        \PHPStan\dumpType(self::${$p}[$k]);
    }
    /** @param 'a'|'b' $p */
    function replaced(string $p, string $k): void {
        if (!\is_string(self::${$p}[$k])) { return; }
        self::$b = [];
        \PHPStan\dumpType(self::${$p}[$k]);
    }
    /** @param 'a'|'b' $p */
    function called(string $p, string $k): void {
        if (!\is_string(self::${$p}[$k])) { return; }
        self::fill();
        \PHPStan\dumpType(self::${$p}[$k]);
    }
    /** @phpstan-impure */
    static function fill(): int { self::$a = ['x' => 1]; return 1; }
}
