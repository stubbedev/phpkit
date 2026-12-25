<?php
namespace HiddenCallbacks;
class Formatter
{
    private function quoted(string $text): string { return $text; }
    protected static function trimmed(string $text): string { return $text; }
    /** @return list<string> */
    public function all(): array { return array_map([$this, 'quoted'], ['a']); }
}
class Wide extends Formatter
{
    /** @return list<string> */
    public function all(): array { return array_map([$this, 'trimmed'], ['a']); }
    /** @return list<string> */
    public function quotedAll(): array { return array_map([new Formatter(), 'quoted'], ['a']); }
}
/** @return list<string> */
function outside(Formatter $formatter): array { return array_map([$formatter, 'quoted'], ['a']); }
/** @return list<string> */
function named(): array { return array_map('HiddenCallbacks\Formatter::trimmed', ['a']); }
function buffered(Formatter $formatter): void { ob_start([$formatter, 'quoted']); }
