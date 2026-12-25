<?php
class EmptyOffsets {
    /** @var array<string, string> */ private array $names = [];
    /** @var array<string, array<string,string>> */ private array $lists = [];
    /** @param array<string,int<0,max>> $counts
        @param array<string,int> $ints
        @param array<string,list<string>> $rows */
    public function a(array $counts, array $ints, array $rows, string $k): void {
        if (empty($counts[$k])) { echo 1; }
        if (empty($ints[$k])) { echo 1; }
        if (empty($rows[$k])) { echo 1; }
        if (empty($this->names[$k])) { echo 1; }
        if (empty($this->lists[$k][$k])) { echo 1; }
        if (empty($this->lists[$k])) { echo 1; }
        $counts[$k] = strlen($k);
        if (empty($counts[$k])) { echo 1; }
        if (empty($ints['a'])) { echo 1; }
    }
    public function b(string $n, string $p): void {
        if (isset($this->lists[$n])) { unset($this->lists[$n][$p]);
        if (empty($this->lists[$n])) { echo 1; } }
        unset($this->lists[$n][$p]);
        if (empty($this->lists[$n])) { unset($this->lists[$n]); }
    }
}
