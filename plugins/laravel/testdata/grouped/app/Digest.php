<?php

namespace App;

use Illuminate\Database\Query\Builder;
use Illuminate\Support\Collection;

final class Digest
{
    private const string AUTHOR = 'author_id';

    private ?Collection $kept = null;

    public function chunks(Builder $query, string $key): void
    {
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('author_id') as $ofColumn) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy(self::AUTHOR, true) as $ofConstant) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->values()->groupBy('author_id')->values() as $ofChain) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('votes') as $ofNumber) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('title') as $ofTypedAccessor) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('tags') as $ofArrayCast) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('state') as $ofClassCast) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('sources') as $ofProperty) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('labels') as $ofArrayAccessor) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('untyped') as $ofUntypedAccessor) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('line_items') as $ofAttribute) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('author.name') as $ofPath) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('lines.*.sku') as $ofItems) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy('{first}') as $ofFirst) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy(['author_id', 'tags']) as $ofLevels) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy(...['tags']) as $ofUnpacked) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy(preserveKeys: 'author_id', groupBy: 'tags') as $ofNamed) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy(static fn () => []) as $ofCallback) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->map(static fn () => ['author_id' => []])->groupBy('author_id') as $ofMapped) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->filter()->groupBy('author_id') as $ofFiltered) {
            }
        });
        $query->chunk(10, function (Collection $rows) use ($key): void {
            foreach ($rows->groupBy($key) as $ofVariable) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy(static fn () => 1) as $groupByCallback) {
                foreach ($groupByCallback as $inGroup) {
                }
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows->groupBy(['author_id', 'tags']) as $ofLevel) {
                foreach ($ofLevel as $inLevel) {
                }
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            foreach ($rows as $changedRow) {
                $changedRow->author_id = [];
            }
            foreach ($rows->groupBy('author_id') as $pastChangingRows) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            $rows->map(static function (object $row): void {
                $row->author_id = [];
            });
            foreach ($rows->groupBy('author_id') as $pastChangingInMap) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            $rows->first()->author_id = [];
            foreach ($rows->groupBy('author_id') as $pastChangingFirst) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            $alias = $rows;
            $first = $alias->first();
            $first->author_id = [];
            foreach ($rows->groupBy('author_id') as $pastChangingByAlias) {
            }
        });
        $query->chunk(10, function (Collection $rows): void {
            $first = $rows->first();
            foreach ($rows->groupBy('author_id') as $pastReading) {
            }
        });
    }

    /** @param Collection<int, Post> $given */
    public function given(Collection $given): void
    {
        if ($given->isEmpty()) {
            return;
        }
        foreach ($given->groupBy('author_id') as $ofParameter) {
        }
    }

    public function got(): void
    {
        $posts = Post::query()->get();
        foreach ($posts->groupBy('author_id') as $ofUnguardedQuery) {
        }
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        foreach ($posts->groupBy('author_id') as $ofGuardedQuery) {
        }
    }
}
