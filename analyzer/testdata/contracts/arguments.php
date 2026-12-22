<?php

namespace Arguments;

class Binding
{
    public int $x = 1;

    /**
     * @param-closure-this \stdClass $f
     */
    public function bind(callable $f, int $x = 1): void
    {
        $f();
    }

    /**
     * @param-closure-this \stdClass $f
     */
    public static function bindStatic(callable ...$f): void
    {
        echo 1;
    }

    /**
     * @param-closure-this \stdClass $f
     */
    public function __construct(callable $f)
    {
        $f();
    }
}

/**
 * @param-closure-this \stdClass $f
 */
function bind(callable $f): void
{
    $f();
}

function binds(Binding $b): void
{
    bind(static function (): void {
        echo 1;
    });
    bind(function (): void {
        echo 1;
    });
    bind(static fn (): int => 1);
    bind(static fn () => print(1));
    $b->bind(static fn () => print(1));
    $b->bind(x: 2, f: static fn () => print(1));
    Binding::bindStatic(static fn () => print(1), static fn () => print(1));
    $f = static fn () => print(1);
    bind($f);
    new Binding(static fn () => print(1));
    bind((static fn () => print(1)));
    \Closure::bind(static fn () => print(1), $b);
    (static fn () => print(1))->bindTo($b);
}

function patterns(string $s, string $t): void
{
    preg_match('/' . preg_quote($s) . '/', $t);
    preg_match('/' . preg_quote($s, '/') . '/', $t);
    preg_match('/' . preg_quote($s, '#') . '/', $t);
    preg_match('#' . preg_quote($s) . '#', $t);
    preg_match('~' . preg_quote($s) . '~', $t);
    preg_match('~' . preg_quote($s, '/') . '~i', $t);
    preg_match('~a' . preg_quote($s) . 'b' . preg_quote($t) . '~', $t);
    preg_match('(' . preg_quote($s) . ')', $t);
    preg_match("~{$s}" . preg_quote($s) . '~', $t);
    preg_match($s . preg_quote($s) . '~', $t);
    preg_match_all('  ~' . preg_quote($s) . '~', $t);
    preg_replace(['~' . preg_quote($s) . '~', '/a/'], '', $t);
    preg_replace('~' . preg_quote($s) . '~', '', $t);
    preg_replace_callback('~' . preg_quote($s) . '~', static fn (array $m): string => '', $t);
    preg_split(pattern: '~' . preg_quote(str: $s) . '~', subject: $t);
    preg_split(subject: $t, pattern: '~' . preg_quote(delimiter: '/', str: $s) . '~');
    preg_filter(['~' . preg_quote($s) . '~'], '', $t);
    preg_grep('~' . preg_quote($s) . '~', [$t]);
    preg_grep(['~' . preg_quote($s) . '~'], [$t]);
    preg_replace_callback_array(['~' . preg_quote($s) . '~' => static fn (array $m): string => ''], $t);
    preg_match('' . preg_quote($s) . '~', $t);
    preg_match(('/' . preg_quote($s)) . '/', $t);
    preg_match('/' . (preg_quote($s) . '/'), $t);
    preg_match('/' . (rand(0, 1) ? preg_quote($s) : '') . '/', $t);
    preg_match(preg_quote($s) . '/', $t);
    preg_match('/' . preg_quote($s, null) . '/', $t);
    preg_match('/' . preg_quote($s, '') . '/', $t);
    preg_match('/' . preg_quote($s, rand(0, 1) ? '/' : '~') . '/', $t);
    $d = rand(0, 1) ? '/' : '~';
    preg_match($d . preg_quote($s) . $d, $t);
    preg_match($d . preg_quote($s, '~') . $d, $t);
    preg_match($d . preg_quote($s, '%') . $d, $t);
    preg_match('/' . implode('|', array_map('preg_quote', [$s])) . '/', $t);
    $p = '/' . preg_quote($s) . '/';
    preg_match($p, $t);
    \preg_match('/' . \PREG_QUOTE($s) . '/', $t);
    preg_match("/$s" . preg_quote($s) . '/', $t);
    preg_match('{' . preg_quote($s, '/') . '}', $t);
    preg_match(sprintf('/%s', $s) . preg_quote($s) . '/', $t);
    preg_match(...['/' . preg_quote($s) . '/', $t]);
    preg_match('/' . preg_quote(...[$s]) . '/', $t);
    preg_match("\n/" . preg_quote($s) . '/', $t);
}
