<?php
namespace Reference\KeyedOtherwise;
final class Read {
    /** @param list<string> $l
     * @param array<int|string, string> $a
     * @param array<int, string> $i
     * @param non-empty-list<int> $n
     * @param array<string, int> $s
     * @param int<0, max>|false $f
     * @param array{0: string, 1?: string} $o
     * @param array{string, string} $sh */
    public function f(array $l, array $a, array $i, array $n, array $s, ?int $k, int|false $f, int $m, int|string $u, ?string $t, array $o, array $sh, string $str): void {
        echo $l[$k];
        echo $a[$k];
        echo $i[$k];
        echo $n[$k];
        echo $s[$k];
        echo $l[$f];
        echo $l[$m];
        echo $n[$m];
        echo $l[$u];
        echo $l[$t];
        echo $s[$t];
        echo $o[$k];
        echo $sh[$k];
        echo $sh[$m];
        echo $l[null];
        echo array_keys($a)[$k];
        echo $i[$u];
        echo $i[$t];
        echo $i[$str];
        echo $l[$str];
        echo $s[$u];
        echo $s[$m];
        echo $i[$f];
        echo $l[$k] ?? 1;
        echo $l[$m ? $m : 'a'];
    }

    /** @param list<string> $names */
    public function found(string $name, array $names, bool $either): string
    {
        return $names[array_search($name, $names, true)] . $names[$either];
    }

    /**
     * @param list<string> $lines
     * @param array<mixed> $offsets
     */
    public function shifted(array $lines, array $offsets, int $line): string
    {
        return $lines[($offsets['a'] ?? 0) + $line];
    }
}
