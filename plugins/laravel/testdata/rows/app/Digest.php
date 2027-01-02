<?php

namespace App;

use Illuminate\Database\Query\Builder;
use Illuminate\Support\Collection;

final class Digest
{
    public function ofModel(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->groupBy('client_id') as $ofModel) {
        }
    }

    public function ofOrderedQuery(string $key): void
    {
        $rows = File::query()->where('size', 1)->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->groupBy('client_id') as $ofOrderedQuery) {
        }
    }

    public function ofCastModel(string $key): void
    {
        $rows = Listing::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->groupBy('client_id') as $ofCastModel) {
        }
    }

    public function ofRebuiltQuery(string $key): void
    {
        $rows = Rebuilt::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->groupBy('client_id') as $ofRebuiltQuery) {
        }
    }

    public function pastValues(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->values() as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastValues) {
        }
    }

    public function pastValuesUsed(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->values() as $other) {
            $other->client_id = [];
        }
        foreach ($rows->groupBy('client_id') as $pastValuesUsed) {
        }
    }

    public function pastValuesUsedLater(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->values() as $other) {
        }
        $other->client_id = [];
        foreach ($rows->groupBy('client_id') as $pastValuesUsedLater) {
        }
    }

    public function pastMapToScalar(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->map(static fn (File $file): int => 1) as $one) {
            if ($one === 1) {
                continue;
            }
        }
        foreach ($rows->groupBy('client_id') as $pastMapToScalar) {
        }
    }

    public function pastMapToItem(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->map(static fn (File $file) => $file) as $one) {
            $one->client_id = [];
        }
        foreach ($rows->groupBy('client_id') as $pastMapToItem) {
        }
    }

    public function pastMapThatWrites(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->map(static function (File $file): int {
            $file->client_id = [];

            return 1;
        }) as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastMapThatWrites) {
        }
    }

    public function pastKeyBy(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('id') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastKeyBy) {
        }
    }

    public function pastPath(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('owner.name') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastPath) {
        }
    }

    public function pastVariableKey(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy($key) as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastVariableKey) {
        }
    }

    public function pastToArray(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->toArray() as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastToArray) {
        }
    }

    public function pastNoisyToArray(string $key): void
    {
        $rows = Noisy::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->toArray() as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastNoisyToArray) {
        }
    }

    public function pastAccessor(string $key): void
    {
        $rows = Noisy::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('size') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastAccessor) {
        }
    }

    public function pastOtherColumn(string $key): void
    {
        $rows = Noisy::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('id') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastOtherColumn) {
        }
    }

    public function pastRelation(string $key): void
    {
        $rows = Related::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('files') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastRelation) {
        }
    }

    public function pastRelatedToArray(string $key): void
    {
        $rows = Related::query()->with('files')->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->toArray() as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastRelatedToArray) {
        }
    }

    public function pastColumnOfRelated(string $key): void
    {
        $rows = Related::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('id') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastColumnOfRelated) {
        }
    }

    public function pastHook(string $key): void
    {
        $rows = Hooked::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('size') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastHook) {
        }
    }

    public function pastClassCast(string $key): void
    {
        $rows = Priced::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->toArray() as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastClassCast) {
        }
    }

    public function pastColumnOfPriced(string $key): void
    {
        $rows = Priced::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('id') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastColumnOfPriced) {
        }
    }

    public function pastCastColumn(string $key): void
    {
        $rows = Priced::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->keyBy('price') as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastCastColumn) {
        }
    }

    public function pastWritingArgument(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->values()->take($this->clear($rows)) as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastWritingArgument) {
        }
    }

    public function pastLoopInGroups(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->groupBy('tags')->values() as $other) {
        }
        foreach ($rows->groupBy('client_id') as $pastLoopInGroups) {
        }
    }

    public function pastAll(string $key): void
    {
        $rows = File::query()->get();
        if ($rows->isEmpty()) {
            return;
        }
        foreach ($rows->values() as $value) {
        }
        foreach ($rows->keyBy('id') as $keyed) {
        }
        foreach ($rows->toArray() as $listed) {
        }
        foreach ($rows->groupBy('client_id') as $pastAll) {
        }
    }

    public function same(Builder $query): void
    {
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->map(static fn (File $row): File => $row)->groupBy('client_id') as $ofSame) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->map(static function ($row): File {
                return $row;
            })->groupBy('client_id') as $ofSameByClosure) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->map(static fn ($row) => $row)->groupBy('client_id') as $ofSameOfAny) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->map(static fn ($row): string => $row)->groupBy('client_id') as $ofText) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->map(static fn ($row): File => new File(['client_id' => []]))->groupBy('client_id') as $ofMade) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->map(static fn ($row, $key): mixed => $key)->groupBy('client_id') as $ofKeys) {
            }
        });
    }

    private function clear(Collection $rows): int
    {
        $rows->first()->client_id = [];

        return 1;
    }

    /** @param Collection<int, File> $given */
    public function given(Collection $given): void
    {
        if ($given->isEmpty()) {
            return;
        }
        $given->toArray();
        foreach ($given as $pastToArrayOfParameter) {
        }
    }

    public function keyed(Builder $query, string $key): void
    {
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->map(static fn (File $row): File => $row)->keyBy('id') as $first) {
            }
            foreach ($rows->map(static fn (File $row): File => $row)->groupBy('client_id') as $ofSameAgain) {
            }
        });
        $query->chunk(10, function (Collection $rows) use ($key): void {
            foreach ($rows->groupBy($key) as $second) {
            }
            foreach ($rows->map(static fn (File $row): File => $row)->groupBy('client_id') as $ofSamePastVariableKey) {
            }
        });
    }
}
