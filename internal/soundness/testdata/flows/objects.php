<?php

namespace App\Objects;

use function App\sink;

class Box
{
    public string $plain = 'plain default';
    public static string $shared = 'static default';
    public const string FIXED = 'constant';

    public function __construct(protected string $held, public array $list = [])
    {
        $this->list[] = 'added';
    }

    public function get(): string
    {
        return $this->held;
    }

    public function with(string $held): static
    {
        $new = clone $this;
        $new->held = $held;

        return $new;
    }
}

final class Sub extends Box
{
    public const string FIXED = 'constant of sub';

    public function get(): string
    {
        return parent::get() . static::FIXED;
    }
}

final class Hooked
{
    private string $kept = 'kept';
    public string $name {
        get => $this->kept . 'read';
        set => $value . 'written';
    }
    public string $seen {
        get {
            return $this->kept;
        }
        set(string $given) {
            $this->kept = $given;
        }
    }
}

enum Suit: string
{
    case Hearts = 'hearts';
    case Spades = 'spades';

    public const string BEST = 'best';

    public function label(): string
    {
        return ucfirst($this->value) . self::BEST;
    }
}

const LOOSE = 'loose constant';
define('App\Objects\DEFINED', 'defined constant');

function objects(): void
{
    $box = new Sub('boxed', ['given']);
    sink($box->get());
    sink($box->with('replaced')->get());
    sink($box->list);
    sink(Box::$shared . Box::FIXED . $box->plain);
    Box::$shared = 'static later';
    sink(Sub::$shared);
    $box->list['k'] = 'under k';
    sink($box->list['k']);
    sink(LOOSE . \App\Objects\DEFINED . constant('App\Objects\LOOSE'));
    sink(Suit::Hearts->value);
    sink(Suit::from('spades')->label());
}

function hooks(): void
{
    $hooked = new Hooked();
    $hooked->name = 'by the hook';
    sink($hooked->name);
    $hooked->seen = 'by the other hook';
    sink($hooked->seen);
}

function dynamic(string $name): void
{
    $any = new \stdClass();
    $any->label = 'dynamic';
    sink($any->label);
    $any->$name = 'by any name';
    sink($any->$name);
    $cast = (object) ['from' => 'cast'];
    sink($cast->from);
    sink(((array) new Box('cast back'))['plain']);
    sink(json_encode($any));
    sink(get_object_vars(new Box('listed'))['plain']);
    $box = new Box('x');
    $box->{'pla' . 'in'} = 'by a made name';
    sink($box->plain);
    foreach ($box as $each) {
        sink($each);
    }
}

function held(): void
{
    $list = new \ArrayObject(['in an object']);
    $list['more'] = 'offset set';
    $list->append('appended');
    sink($list['more']);
    sink($list->getArrayCopy());
    foreach ($list as $each) {
        sink($each);
    }
    $map = new \SplObjectStorage();
    $map[$list] = 'stored';
    sink($map[$list]);
}

/** @implements \ArrayAccess<string, string> */
final class Slots implements \ArrayAccess, \IteratorAggregate
{
    /** @var array<string, string> */
    private array $slots = ['start' => 'from the start'];

    public function offsetExists(mixed $offset): bool
    {
        return isset($this->slots[$offset]);
    }

    public function offsetGet(mixed $offset): mixed
    {
        return $this->slots[$offset];
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
        $this->slots[$offset ?? 'none'] = $value;
    }

    public function offsetUnset(mixed $offset): void
    {
        unset($this->slots[$offset]);
    }

    public function getIterator(): \Iterator
    {
        return new \ArrayIterator($this->slots);
    }
}

function accessed(): void
{
    $slots = new Slots();
    $slots['a'] = 'in a slot';
    $slots[] = 'in the last';
    sink($slots['a']);
    foreach ($slots as $key => $each) {
        sink($key . $each);
    }
}

function thrown(): void
{
    try {
        throw new \RuntimeException('message', 3, new \LogicException('previous'));
    } catch (\RuntimeException $e) {
        sink($e->getMessage());
        sink($e->getPrevious()?->getMessage());
    }
}

final class Text implements \Stringable
{
    public function __construct(private string $text)
    {
    }

    public function __toString(): string
    {
        return $this->text;
    }
}

function converted(): void
{
    $text = new Text('converted');
    sink("around $text");
    sink((string) $text);
    sink(trim($text));
    sink('before' . $text);
    sink(sprintf('%s formatted', $text));
}
