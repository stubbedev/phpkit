<?php

namespace App\More;

use function App\sink;

trait Named
{
    protected string $title = 'title of the trait';

    public function title(): string
    {
        return $this->title . self::suffix();
    }

    abstract public static function suffix(): string;
}

interface Speaks
{
    public const string HELLO = 'hello';

    public function speak(?string $how = null): string;
}

abstract class Animal implements Speaks
{
    use Named;

    protected static string $kind = 'kind';

    public function __construct(protected ?string $noise = 'noise by default', public readonly Speaks|null $friend = null)
    {
        static::$kind .= 'made';
    }

    public function speak(?string $how = null): string
    {
        return $how ?? $this->noise ?? self::HELLO;
    }

    public static function suffix(): string
    {
        return static::$kind;
    }

    public function fluent(string $noise): static
    {
        $this->noise = $noise;

        return $this;
    }
}

final class Dog extends Animal
{
    protected static string $kind = 'dog';

    public function __construct(string $noise)
    {
        parent::__construct($noise . 'of a dog', new Cat());
    }

    public function speak(?string $how = null): string
    {
        return parent::speak($how);
    }
}

final class Cat extends Animal
{
}

function animals(bool $which): void
{
    $any = $which ? new Dog('barks') : new Cat();
    sink($any->speak());
    sink($any->speak('quietly'));
    sink($any->friend?->speak('to a friend'));
    sink($any->title());
    sink($any->fluent('fluently')->speak());
    $anonymous = new class ('anonymous') {
        public function __construct(public string $of)
        {
        }
    };
    sink($anonymous->of);
    sink((clone $any)->fluent('cloned')->speak());
    sink(unserialize(serialize($anonymous->of)));
}

final class Loose
{
    /** @var array<string, mixed> */
    private array $all = [];

    public function __set(string $name, mixed $value): void
    {
        $this->all[$name] = $value;
    }

    public function __get(string $name): mixed
    {
        return $this->all[$name];
    }

    public function &slot(string $name): mixed
    {
        return $this->all[$name];
    }
}

function loosely(): void
{
    $loose = new Loose();
    $loose->set = 'by __set';
    sink($loose->set);
    $slot = &$loose->slot('set');
    $slot = 'by a reference that was returned';
    sink($loose->set);
}

function arraysByReference(): void
{
    $list = ['m', 'l'];
    array_push($list, 'pushed on');
    sink($list[2]);
    sort($list);
    sink($list[0]);
    array_unshift($list, 'first of all');
    sink(array_shift($list));
    array_splice($list, 1, 0, ['spliced in']);
    sink($list[1]);
    array_walk($list, function (string &$each, int $at, string $with): void {
        $each .= $with;
    }, 'walked');
    sink($list[0]);
    [$one, $other] = [end($list), reset($list)];
    sink($one . $other);
    sink(array_combine(['c1'], ['combined'])['c1']);
    sink(array_column([['name' => 'in a column']], 'name'));
    sink(array_keys(['a key' => 1]));
    sscanf('12 scanned', '%d %s', $number, $word);
    sink($word);
    $lazy = null;
    $lazy ??= 'set when null';
    sink($lazy);
    foreach (['n' => ['deep' => 'nested in a loop']] as $key => ['deep' => $deep]) {
        sink($deep);
    }
}

function lasting(bool $fail): string
{
    $so = 'not yet';
    try {
        $so = 'tried';
        if ($fail) {
            throw new \DomainException('failed');
        }
        $so = 'went well';
    } catch (\LogicException $e) {
        $so = $e->getMessage() . $so;
    } finally {
        sink($so);
    }

    return $so;
}

function jumps(int $times): void
{
    $so = 'at the start';
    again:
    sink($so);
    $so = 'after a jump';
    if ($times-- > 0) {
        goto again;
    }
    $i = 0;
    while (true) {
        if ($i++ > 2) {
            $so = 'left the loop';
            break;
        }
        $so = 'went on';
        continue;
    }
    sink($so);
}

function texts(string $name): void
{
    $in = 'interpolated';
    sink(<<<TEXT
        {$in} here
        TEXT);
    sink("$name: {$in}");
    sink(strtoupper(strrev(strrev('through functions'))));
    sink(vsprintf('%s %s', ['one of two', 'two of two']));
    sink(strtr('a b', ['a' => 'replaced a']));
    sink(preg_replace_callback('/b/', fn(array $m): string => $m[0] . 'by a callback', 'a b'));
    sink(str_replace('x', 'instead of x', 'x'));
    ob_start();
    echo 'printed';
    sink(ob_get_clean());
}

function lazyDefault(Animal $of = new Cat('new in a default'), string $from = Speaks::HELLO): void
{
    sink($of->speak());
    sink($from);
}

function hidden(): \Closure
{
    $count = 'hidden';

    return static function (string $more) use (&$count): string {
        static $calls = 'calls';
        $count .= $more;
        $calls .= $more;

        return $count . $calls;
    };
}

function hides(): void
{
    $one = hidden();
    $one('more once');
    sink($one('more twice'));
    $bound = \Closure::bind(function (string $given): string {
        return $this->noise . $given;
    }, new Dog('bound'), Animal::class);
    sink($bound('to the bound'));
    sink((function (string $given): string {
        return $this->speak($given);
    })->call(new Cat(), 'called with'));
    $method = [new Cat(), 'speak'];
    sink($method('by an array'));
    $static = Cat::class . '::suffix';
    sink($static());
    $class = 'App\More\Cat';
    sink((new $class('by a computed class'))->speak());
    $name = 'speak';
    sink((new Cat())->$name('by a computed method'));
    sink((new \ReflectionMethod(Cat::class, 'speak'))->invoke(new Cat(), 'by reflection'));
}

/** @return iterable<string> */
function &counts(): iterable
{
    static $kept = ['first kept', 'second kept'];
    foreach ($kept as &$each) {
        yield $each;
    }
}

function iterates(): void
{
    foreach (counts() as &$each) {
        $each = 'changed in the generator';
    }
    unset($each);
    foreach (counts() as $each) {
        sink($each);
    }
    $filter = new \CallbackFilterIterator(new \ArrayIterator(['through iterators']), fn(string $s): bool => $s !== '');
    foreach ($filter as $each) {
        sink($each);
    }
    $map = new \WeakMap();
    $key = new Cat();
    $map[$key] = 'in a weak map';
    sink($map[$key]);
    sink([...counts()]);
}

const LOOSE = 'constant of no class';

final class Counted
{
    public const FIXED = 'constant by a class name';

    public static string $total = 'static of the class';

    public string $own = 'own by default';
}

function described(): void
{
    sink(get_class_vars(Counted::class));
    sink((new \ReflectionClass(Counted::class))->getStaticProperties());
    sink((new \ReflectionClass(Counted::class))->getConstants());
    sink((new \ReflectionClass(Counted::class))->getProperties()[1]->getValue(new Counted()));
    foreach (new Counted() as $each) {
        sink($each);
    }
}

function named($class, $constant): void
{
    sink($class::$total);
    sink($class::FIXED);
    $class::$total = 'static by a class name';
    sink(Counted::$total);
    sink(constant($class . $constant));
    sink(constant(__NAMESPACE__ . ('\LOOSE' | '\LOOSE')));
}

described();
named(Counted::class, '::FIXED' | '::FIXED');
lazyDefault();
