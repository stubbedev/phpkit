<?php

namespace App\Restored;

use Attribute;
use ReflectionClass;

use function App\sink;

class Plain
{
    public string $kept = 'plain';
}

final class Listed
{
    public string $kept = 'listed';
}

final class ByHand
{
    public string $kept = 'by hand';

    /** @return array<string, string> */
    public function __serialize(): array
    {
        return ['given' => $this->kept];
    }

    /** @param array<string, string> $data */
    public function __unserialize(array $data): void
    {
        $this->kept = $data['given'] . 'restored';
    }
}

final class Refused
{
    public string $kept = 'refused';

    public function __wakeup(): void
    {
        throw new \LogicException('refused');
    }
}

final class OfFile extends \SplFileInfo
{
    public string $kept = 'of a file';
}

abstract class Base
{
    public string $kept = 'base';
}

final class Heir extends Base
{
}

#[Attribute]
final class Marked
{
    public function __construct(public string $name = 'unmarked', public string $label = 'unlabelled')
    {
    }
}

#[Marked('marked', label: 'labelled')]
final class Subject
{
    public function greeted(string $greeting = 'hello'): string
    {
        return $greeting;
    }
}

function properties(): void
{
    sink((new Plain())->kept . '');
    sink((new Listed())->kept . '');
    sink((new ByHand())->kept . '');
    sink((new Refused())->kept . '');
    sink((new OfFile('app.php'))->kept . '');
    sink((new Heir())->kept . '');
}

function listed(): void
{
    $text = serialize(new Listed());
    sink(unserialize($text, ['allowed_classes' => [Listed::class]])->kept . '');
    sink(unserialize($text, ['allowed_classes' => false]));
}

function restored(): void
{
    $restored = unserialize(serialize(new ByHand()));
    sink($restored);
    sink($restored->kept . '');
}

function reflected(): void
{
    $attribute = (new ReflectionClass(Subject::class))->getAttributes()[0];
    sink($attribute->getArguments()[0] . '');
    sink($attribute->getArguments()['label'] . '');
    $marked = $attribute->newInstance();
    sink($marked->name . '');
    sink($marked->label . '');
    sink((new ReflectionClass(Subject::class))->getMethods()[0]->getParameters()[0]->getDefaultValue());
}
