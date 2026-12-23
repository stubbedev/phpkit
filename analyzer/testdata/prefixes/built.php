<?php

namespace App\Uses;

use App\Other\Calling;
use App\Other\Names;

use function App\Other\made;

trait Named
{
    public function inTrait(string $meta): string
    {
        return __NAMESPACE__ . '\\' . $meta;
    }
}

final class Built
{
    use Named;

    private const PREFIX = 'App\\Const\\';

    public function concatenated(string $meta): object
    {
        $class = 'App\\Meta\\' . $meta;
        return new $class($this);
    }

    public function fromNamespace(string $meta): object
    {
        $class = __NAMESPACE__ . '\\' . $meta . 'Meta';
        return new $class($this);
    }

    public function interpolated(string $meta, int $n): void
    {
        $class = "App\\{$meta}\\X";
        $late = "{$n}App\\{$meta}";
        echo $class, $late;
    }

    public function formatted(string $meta, int $n, string ...$rest): void
    {
        $class = sprintf('%s\%s', __NAMESPACE__, $meta);
        $escaped = sprintf('a%%b%d%s', 5, $class);
        $padded = sprintf('App\%5s', $meta);
        $number = sprintf('App\%05d%s', 7, $meta);
        $unknown = sprintf('App\%s', ...$rest);
        $open = sprintf('%s\%s', $meta, $n);
        $built = sprintf('App\\' . $meta . '%s', $n);
        echo $class, $escaped, $padded, $number, $unknown, $open, $built;
    }

    public function constant(string $meta): void
    {
        $class = self::PREFIX . $meta;
        $class .= 'Suffix';
        echo $class;
    }

    public function returned(string $meta, bool $which): void
    {
        $own = self::metaClass($meta);
        $exact = static::metaClass($meta);
        $chained = self::chained($meta);
        $either = self::either($meta, $which);
        $nullable = self::nullable($meta, $which);
        $coerced = self::coerced($meta, $which);
        $local = localName($meta);
        $foreign = Names::of($meta);
        $function = made($meta);
        $inherited = Child::of($meta);
        $overridable = Names::late($meta);
        $recursive = self::recursive($meta);
        $assigned = self::assigned($meta);
        $traited = Child::traited($meta);
        echo $own, $exact, $chained, $either, $nullable, $coerced, $local, $foreign, $function, $inherited, $overridable, $recursive, $assigned, $traited;
    }

    private static function metaClass(string $meta): string
    {
        return sprintf('%s\%s', __NAMESPACE__, ucfirst($meta) . 'Meta');
    }

    private static function chained(string $meta): string
    {
        $class = self::metaClass($meta);
        return $class . 'Chained';
    }

    private static function either(string $meta, bool $which): string
    {
        if ($which) {
            return 'App\\A' . $meta;
        }
        return 'App\\B' . $meta;
    }

    private static function nullable(string $meta, bool $which): ?string
    {
        return $which ? 'App\\N' . $meta : null;
    }

    private static function coerced(string $meta, bool $which): string
    {
        if ($which) {
            return 5;
        }
        return 'App\\C' . $meta;
    }

    private static function recursive(string $meta): string
    {
        if ($meta === '') {
            return 'App\\R';
        }
        return self::recursive(substr($meta, 1));
    }

    private static function assigned(string $meta): string
    {
        $class = 'App\\First\\' . $meta;
        if ($meta === 'x') {
            $class = 'App\\Second\\' . $meta;
        }
        return $class;
    }

    public function narrowed(string $meta, bool $which): void
    {
        $class = 'App\\' . $meta;
        if (class_exists($class)) {
            echo $class;
        }
        $joined = $which ? 'App\\A' . $meta : 'App\\B' . $meta;
        if ($which) {
            $joined = 'Lib\\' . $meta;
        }
        echo $joined;
    }

    public function looped(string $meta, int $n): void
    {
        $grown = 'ab' . $meta;
        $prepended = 'ab' . $meta;
        $a = 'abcd' . $meta;
        $b = 'abc' . $meta;
        $c = 'ab' . $meta;
        $d = 'a' . $meta;
        $e = 'z' . $meta;
        while ($n-- > 0) {
            $grown .= 'c';
            $prepended = 'a' . $prepended;
            $a = $b;
            $b = $c;
            $c = $d;
            $d = $e;
        }
        echo $grown, $prepended, $a, $b, $c, $d;
    }

    public function changed(string $meta): void
    {
        $offset = 'App\\' . $meta;
        $offset[0] = 'B';
        $stepped = 'Az' . $meta;
        $after = ++$stepped;
        $listed = ['App\\' . $meta];
        echo $offset, $stepped, $after, $listed[0];
    }

    public function remembered(string $meta, bool $which): void
    {
        if ($which) {
            $class = 'App\\A' . $meta;
            $exists = class_exists($class);
        } else {
            $class = 'App\\B' . $meta;
            $exists = class_exists($class);
        }
        if ($exists) {
            echo $class;
        }
    }

    public function statics(string $meta): void
    {
        static $held = 'App';
        echo $held;
        $held = 'Ap' . $meta;
    }
}

function localName(string $meta): string
{
    return "App\\Local\\$meta";
}

final class Caller
{
    public function calling(string $meta, callable $made): void
    {
        $mapped = Calling::called($meta);
        $called = Calling::callable($meta, $made);
        $own = (new Calling())->own($meta, $made);
        echo $mapped, $called, $own;
    }
}
