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
