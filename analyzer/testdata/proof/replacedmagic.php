<?php
namespace ReplacedMagic;
class Magic
{
    /** @param list<mixed> $arguments */
    public function __call(string $name, array $arguments): int { return count($arguments); }
    /** @param list<mixed> $arguments */
    public static function __callStatic(string $name, array $arguments): int { return count($arguments); }
    public function __get(string $name): int { return strlen($name); }
    public function called(): int { return $this->envelope(); }
    public static function calledStatically(): int { return static::make(); }
    public function read(): int { return $this->size; }
}
class Replacing extends Magic
{
    public string $size = 'a';
    public int $length = 1;
    public static string $shared = 'a';
    private string $own = 'a';
    public function __construct() { echo $this->own; }
    public function envelope(): string { return 'text'; }
    public static function make(): string { return 'text'; }
    protected function maybe(): ?int { return null; }
    /** @return positive-int */
    public function one(): int { return 1; }
}
class Leaf extends Replacing { public function envelope(): string { return 'b'; } }
