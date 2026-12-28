<?php

namespace Undeclared\Privates;

/** @template T */
class Vault
{
    private $kind = 'vault';

    private ?float $rate = 1.5;

    private string $label = 'vault';

    /** @var T */
    private $kept;

    /** @param T $kept */
    public function __construct($kept)
    {
        $this->kept = $kept;
    }

    public function seen()
    {
        return $this->secret();
    }

    public static function opened(Safe $safe)
    {
        $secret = $safe->secret();
        $kind = $safe->kind;
        $safe->rate = 2.5;
        $rate = $safe->rate;
        $kept = $safe->kept;
        $hidden = $safe->hidden();
        $again = (function () use ($safe) {
            return $safe->secret();
        })();
        $called = [$safe, 'secret']();
        $bound = $safe->secret(...);
        $given = $bound();
        $isSet = isset($safe->rate) ? 'set' : 'unset';
        $either = (rand(0, 1) ? $safe : new Vault('other'))->secret();
        $static = $safe::hidden();

        return [$secret, $kind, $rate, $kept, $hidden, $again, $called, $given, $isSet, $either, $static];
    }

    private function secret()
    {
        return 'vault';
    }

    public static function coded(Safe $safe): array
    {
        $code = $safe->code();
        $label = $safe->label;
        $paired = [$safe, 'code']();
        $bound = $safe->code(...);
        $given = $bound();
        $mapped = array_map([$safe, 'code'], [1]);
        $called = call_user_func([$safe, 'code']);
        $static = $safe::made();

        return [$code, $label, $paired, $given, $mapped, $called, $static];
    }

    private function code(): string
    {
        return 'vault';
    }

    private static function made(): string
    {
        return 'made';
    }

    private static function hidden()
    {
        return 'hidden';
    }
}

/** @extends Vault<int> */
class Safe extends Vault
{
    public $kind = 7;

    public $rate = 'free';

    public int $label = 7;

    public $kept = 'safe';

    public function secret()
    {
        return 7;
    }

    public static function hidden()
    {
        return 8;
    }

    public function code(): int
    {
        return 7;
    }

    public static function made(): int
    {
        return 9;
    }

    public function own()
    {
        return $this->secret();
    }
}

trait Keeps
{
    private function name()
    {
        return self::class;
    }
}

class Keeper
{
    use Keeps;

    public static function named(Kept $kept)
    {
        return $kept->name();
    }
}

final class Kept extends Keeper
{
    use Keeps;
}

trait Fills
{
    private function fill()
    {
        $this->put($this->held);
    }

    private function put($held)
    {
    }
}

final class Filled
{
    use Fills;

    private $held;

    public function filled()
    {
        $this->held = 1;
        $this->fill();
        $held = $this->held;

        return $held;
    }

    private function put(&$held)
    {
        $held = 'filled';
    }
}

function usesPrivates()
{
    $safe = new Safe(3);
    $opened = Vault::opened($safe);
    $coded = Vault::coded($safe);
    $seen = $safe->seen();
    $own = $safe->own();
    $outside = $safe->secret();
    $kind = $safe->kind;
    $filled = (new Filled())->filled();
    $named = Keeper::named(new Kept());
}
