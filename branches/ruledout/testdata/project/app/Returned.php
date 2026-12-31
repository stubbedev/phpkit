<?php

namespace App;

trait Fields
{
    protected const array KINDS = ['name' => 'string', 'age' => 'int'];

    protected function fields(): array
    {
        return array_keys(self::KINDS);
    }
}

abstract class Shaped
{
    abstract protected function shape(): array;

    abstract protected function unshaped(): array;

    protected function kinds(): array
    {
        return [static::class];
    }

    public function draw(): void
    {
        foreach ($this->shape() as $ofEveryBody) {
        }
        foreach ($this->unshaped() as $ofNoBody) {
        }
        foreach ($this->kinds() as $inherited) {
        }
    }
}

trait Shapes
{
    protected function shape(): array
    {
        return self::SHAPES;
    }
}

final class Round extends Shaped
{
    use Shapes;

    private const array SHAPES = ['circle'];
}

interface Listing
{
    public function listed(): array;

    public function emptyInOne(): array;

    public function emptyInAnonymous(): array;

    public function emptyByTrait(): array;
}

trait Constants
{
    public function emptyByTrait(): array
    {
        return self::ITEMS;
    }
}

final class Filling implements Listing
{
    use Constants;

    private const array ITEMS = [1];

    public function listed(): array
    {
        return [1];
    }

    public function emptyInOne(): array
    {
        return [1];
    }

    public function emptyInAnonymous(): array
    {
        return [1];
    }
}

final class Emptying implements Listing
{
    use Constants;

    private const array ITEMS = [];

    public function listed(): array
    {
        return [2];
    }

    public function emptyInOne(): array
    {
        return [];
    }

    public function emptyInAnonymous(): array
    {
        return [2];
    }
}

function listing(): Listing
{
    return new class () implements Listing {
        public function listed(): array
        {
            return [3];
        }

        public function emptyInOne(): array
        {
            return [3];
        }

        public function emptyInAnonymous(): array
        {
            return [];
        }

        public function emptyByTrait(): array
        {
            return [3];
        }
    };
}

function listings(Listing $listing): void
{
    foreach ($listing->listed() as $ofImplementations) {
    }
    foreach ($listing->emptyInOne() as $ofEmptyInOne) {
    }
    foreach ($listing->emptyInAnonymous() as $ofEmptyInAnonymous) {
    }
    foreach ($listing->emptyByTrait() as $ofEmptyByTrait) {
    }
}

class OpenWithNothing extends Open
{
    public function open(): array
    {
        return [];
    }

    public function saidToBeFinal(): array
    {
        return [];
    }
}

class Open
{
    public function open(): array
    {
        return [1];
    }

    public function neverReplaced(): array
    {
        return [1];
    }

    final public function closed(): array
    {
        return [1];
    }

    /** @final */
    public function saidToBeFinal(): array
    {
        return [1];
    }

    public function own(): void
    {
        foreach ($this->open() as $overridable) {
        }
        foreach ($this->closed() as $finalMethod) {
        }
        foreach ($this->saidToBeFinal() as $documentedFinal) {
        }
        foreach ((new self())->open() as $ofNew) {
        }
        foreach ($this->neverReplaced() as $notReplaced) {
        }
    }
}

function rows(): array
{
    return ['a', 'b'];
}

final class Returned
{
    use Fields;

    private array $kept = [1];

    private function eitherWay(bool $flag): array
    {
        if ($flag) {
            return [1, 2];
        }
        return ['x' => 1];
    }

    private function sometimesEmpty(bool $flag): array
    {
        if ($flag) {
            return [1, 2];
        }
        return [];
    }

    /** @return non-empty-array<int> */
    private function saidToHaveItems(array $rows): array
    {
        return $rows;
    }

    private function guarded(array $rows): array
    {
        if ($rows === []) {
            throw new \InvalidArgumentException('rows');
        }
        return array_map(static fn ($row) => $row, $rows);
    }

    private function filtered(array $rows): array
    {
        if (!$rows) {
            return [0];
        }
        return array_filter($rows);
    }

    private function searched(array $rows): array
    {
        return $rows ? array_keys($rows, 1) : [0];
    }

    private function property(): array
    {
        return $this->kept;
    }

    private function referenced(array $rows): array
    {
        if (!$rows) {
            return [0];
        }
        $clear = static function () use (&$rows): void {
            $rows = [];
        };
        $clear();
        return $rows;
    }

    private function finallyEmpty(): array
    {
        try {
            return [1];
        } finally {
            return [];
        }
    }

    private function again(int $depth): array
    {
        return $depth > 0 ? $this->again($depth - 1) : [1];
    }

    private function forever(int $depth): array
    {
        return $depth > 0 ? $this->forever($depth - 1) : [];
    }

    private function maybeNull(bool $flag): ?array
    {
        return $flag ? [1] : null;
    }

    private function through(bool $flag): array
    {
        return $this->eitherWay($flag);
    }

    private function generated(): iterable
    {
        yield 1;
    }

    private static function matched(int $kind): array
    {
        return match ($kind) {
            1 => [1],
            default => [2],
        };
    }

    public function loops(bool $flag, array $rows, int $kind, Open $open): void
    {
        foreach ($this->eitherWay($flag) as $ofEither) {
        }
        foreach ($this->sometimesEmpty($flag) as $ofSometimes) {
        }
        foreach ($this->saidToHaveItems($rows) as $ofDocumented) {
        }
        foreach ($this->guarded($rows) as $ofGuarded) {
        }
        foreach ($this->filtered($rows) as $ofFiltered) {
        }
        foreach ($this->searched($rows) as $ofSearched) {
        }
        foreach ($this->property() as $ofProperty) {
        }
        foreach ($this->referenced($rows) as $ofReferenced) {
        }
        foreach ($this->finallyEmpty() as $ofFinally) {
        }
        foreach ($this->again($kind) as $ofAgain) {
        }
        foreach ($this->forever($kind) as $ofForever) {
        }
        foreach ($this->maybeNull($flag) as $ofMaybe) {
        }
        foreach ($this->through($flag) as $ofThrough) {
        }
        foreach ($this->generated() as $ofGenerated) {
        }
        foreach (self::matched($kind) as $ofMatched) {
        }
        foreach ($this->fields() as $ofTrait) {
        }
        foreach (rows() as $ofFunction) {
        }
        foreach ($open->open() as $ofOther) {
        }
        foreach ($open->closed() as $ofOtherFinal) {
        }
        $taken = $this->eitherWay($flag);
        array_pop($taken);
        foreach ($taken as $ofPopped) {
        }
        foreach (array_values($this->through($flag)) as $ofValues) {
        }
        foreach (array_chunk($this->through($flag), 5) as $ofChunks) {
        }
        foreach (array_chunk($rows, 5) as $ofUnknownChunks) {
        }
        foreach (range($kind, 3) as $ofRange) {
        }
        foreach (array_map(static fn (int $at): int => $at, range($kind, $kind + 2)) as $ofMappedRange) {
        }
        foreach (array_map(static fn (string $at): string => $at, str_split(implode($rows))) as $ofMappedSplit) {
        }
    }

    /** @param list<int> $rows */
    public function skipped(?Open $maybe, array $rows, array $more, array $named): void
    {
        $maybe?->closed($rows = [1]);
        foreach ($rows as $assignedInWhatIsSkipped) {
        }
        $first = $maybe?->closed()[count($more = [0])];
        foreach ($more as $assignedInSkippedIndex) {
        }
        $first = $maybe?->{implode($named = ['name'])};
        foreach ($named as $assignedInSkippedName) {
        }
    }

    public function taken(Open $surely, array $rows): void
    {
        $surely->closed($rows = [1]);
        foreach ($rows as $assignedInWhatRuns) {
        }
    }
}
