<?php

namespace App;

use Illuminate\Database\Eloquent\Builder as ModelQuery;
use Illuminate\Database\Eloquent\Collection as Posts;
use Illuminate\Database\Query\Builder;
use Illuminate\Support\Collection;

final class Digest
{
    private ?Collection $kept = null;

    /** @param Posts<int, Post> $posts */
    public function guarded(Posts $posts, Posts $other, bool $flag): void
    {
        if ($posts->isEmpty()) {
            foreach ($posts as $whenEmpty) {
            }
            return;
        }
        foreach ($posts as $pastGuard) {
        }
        foreach ($other as $unguarded) {
        }
        foreach ($posts->values() as $ofValues) {
        }
        foreach ($posts->all() as $ofAll) {
        }
        foreach ($posts->keys()->map(static fn (int $key): int => $key + 1) as $ofChain) {
        }
        foreach ($posts->filter() as $ofFilter) {
        }
        foreach ($posts->filter()->values() as $ofFilteredValues) {
        }
        foreach ($posts->chunk(2) as $part) {
            foreach ($part as $inPart) {
            }
        }
        foreach ($posts->chunk($flag ? 1 : 0) as $ofUnknownSize) {
        }
        foreach ($flag ? $posts : $posts->values() as $ofEither) {
        }
        foreach ($flag ? $posts : $other as $ofEitherUnguarded) {
        }
        foreach ($posts as $stillGuarded) {
        }
        $posts->pop();
        foreach ($posts as $pastPop) {
        }
    }

    public function filled(Posts $posts, Posts $other, bool $flag): void
    {
        if ($posts->isNotEmpty() && $flag) {
            foreach ($posts as $whenFilled) {
            }
        }
        foreach ($posts as $pastWhenFilled) {
        }
        if ($other->isNotEmpty() || $flag) {
            foreach ($other as $whenEither) {
            }
        }
    }

    /** @param Posts<int, Post> $posts */
    public function documented($posts): void
    {
        if ($posts->isEmpty()) {
            return;
        }
        foreach ($posts as $onlyDocumented) {
        }
    }

    public function handed(Posts $first): void
    {
        if ($first->isEmpty()) {
            return;
        }
        $this->drain($first);
        foreach ($first as $pastHanding) {
        }
    }

    public function aliased(Posts $second, Posts $other): void
    {
        if ($second->isEmpty() || $other->isEmpty()) {
            return;
        }
        $alias = $second;
        foreach ($alias as $ofAlias) {
        }
        $alias->pop();
        foreach ($second as $pastAlias) {
        }
        foreach ($other as $ofWhatMayBeTheSame) {
        }
    }

    public function mapped(Posts $third): void
    {
        if ($third->isEmpty()) {
            return;
        }
        foreach ($third->map(static fn (Post $post) => $third->pop()) as $ofDrainingMap) {
        }
        foreach ($third as $pastDrainingMap) {
        }
    }

    public function unset(Posts $fourth): void
    {
        if ($fourth->isEmpty()) {
            return;
        }
        unset($fourth[0]);
        foreach ($fourth as $pastUnset) {
        }
    }

    public function arrays(Posts $posts, array $ids, Post $post): void
    {
        if ($posts->isEmpty()) {
            return;
        }
        $ids[] = 1;
        foreach ($posts as $pastAppending) {
        }
        $names = ['a' => 1, 'b' => 2];
        unset($names[$post->title]);
        foreach ($posts as $pastUnsettingNumber) {
        }
        unset($ids[1]);
        foreach ($posts as $pastUnsettingWhatMayRunCode) {
        }
    }

    public function later(Posts $fifth): void
    {
        if ($fifth->isEmpty()) {
            return;
        }
        $later = static fn () => $fifth->pop();
        foreach ($fifth as $beforeLater) {
        }
        $later();
        foreach ($fifth as $pastLater) {
        }
    }

    public function looped(Posts $posts, int $times): void
    {
        if ($posts->isEmpty()) {
            return;
        }
        for ($i = 0; $i < $times; $i++) {
            foreach ($posts as $drainedLater) {
            }
            $posts->pop();
        }
    }

    /** @param Posts<int, Post> $quiet */
    public function quietlyLooped(Posts $quiet, int $times): void
    {
        if ($quiet->isEmpty()) {
            return;
        }
        for ($i = 0; $i < $times; $i++) {
            foreach ($quiet as $inQuietLoop) {
            }
        }
    }

    public function property(): void
    {
        $posts = Post::query()->where('title')->get();
        if ($posts->isEmpty()) {
            return;
        }
        $this->kept = $posts;
        $this->touch();
        foreach ($posts as $pastStoring) {
        }
    }

    public function own(): void
    {
        $posts = Post::query()->where('title')->get();
        foreach ($posts as $ofQuery) {
        }
        if ($posts->isEmpty()) {
            return;
        }
        $this->touch();
        foreach ($posts as $pastForeignCode) {
        }
        $titles = $posts->map(static function (Post $post): string {
            $post->save();

            return $post->title;
        });
        $this->touch();
        foreach ($titles as $ofOwnMap) {
        }
        $posts = Post::query()->get();
        foreach ($posts as $pastReassigning) {
        }
    }

    public function lent(int $times): void
    {
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        $this->touch();
        foreach ($posts as $beforeLending) {
        }
        $this->kept = $posts;
        $this->touch();
        foreach ($posts as $pastLending) {
        }
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        $this->touch();
        foreach ($posts as $pastLendingAnother) {
        }
    }

    public function lentInLoop(int $times): void
    {
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        for ($i = 0; $i < $times; $i++) {
            $this->touch();
            foreach ($posts as $lentRoundBefore) {
            }
            $this->kept = $posts;
        }
    }

    public function lentAtOnce(): void
    {
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        $titles = $posts->map(fn (Post $post) => $this->drain($posts));
        foreach ($posts as $pastLendingAtOnce) {
        }
    }

    public function lentByGoto(): void
    {
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        again:
        $this->touch();
        foreach ($posts as $lentBeforeGoto) {
        }
        $this->kept = $posts;
        goto again;
    }

    public function held(): void
    {
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        $this->kept = $posts->values();
        $all = func_get_args();
        $this->touch();
        foreach ($posts as $besideArguments) {
        }
    }

    public function parts(): void
    {
        $parts = Post::query()->get()->chunk(2);
        foreach ($parts as $ofUnguardedParts) {
            foreach ($ofUnguardedParts as $inAPart) {
            }
        }
        foreach ($parts as $drained) {
            $drained->pop();
        }
        foreach ($parts as $again) {
            foreach ($again as $inADrainedPart) {
            }
        }
        foreach (Post::query()->get()->chunk(1) as $single) {
            $this->touch();
            foreach ($single as $inASingle) {
            }
        }
        foreach (Post::query()->get()->chunk(1) as $popped) {
            foreach ($popped as $beforePop) {
            }
            $popped->pop();
            foreach ($popped as $inAPoppedSingle) {
            }
        }
    }

    public function changedParts(int $times): void
    {
        $changed = Post::query()->get()->chunk(2);
        $this->touch();
        foreach ($changed as $beforeChange) {
            foreach ($beforeChange as $inFreshPart) {
            }
            $beforeChange->pop();
            foreach ($beforeChange as $inChangedPart) {
            }
        }
        foreach ($changed as $changedBefore) {
            foreach ($changedBefore as $inPartOfBefore) {
            }
        }
        $taken = Post::query()->get()->chunk(2);
        $first = $taken->first();
        $first?->pop();
        foreach ($taken as $maybeTaken) {
            foreach ($maybeTaken as $inTakenPart) {
            }
        }
        $reached = Post::query()->get()->chunk(2);
        foreach ($reached as $reaching) {
            foreach ($reaching as $inReachedPart) {
            }
            $reached->last()?->pop();
        }
        $repeated = Post::query()->get()->chunk(2);
        for ($i = 0; $i < $times; $i++) {
            foreach ($repeated as $repeatedPart) {
                foreach ($repeatedPart as $inRepeatedPart) {
                }
                $repeatedPart->pop();
            }
        }
        $lent = Post::query()->get()->chunk(2);
        $this->kept = $lent;
        foreach ($lent as $lentPart) {
            foreach ($lentPart as $inLentPart) {
            }
            $this->touch();
            $this->kept?->last()?->pop();
        }
        $mapped = Post::query()->get()->chunk(2);
        $mapped->map(static fn (Collection $part) => $part->pop());
        foreach ($mapped as $mappedPart) {
            foreach ($mappedPart as $inMappedPart) {
            }
        }
        $kept = Post::query()->get()->chunk(2);
        foreach ($kept as $keptPart) {
        }
        foreach ($kept as $poppedPart) {
            $poppedPart->pop();
        }
        foreach ($keptPart as $inPoppedPart) {
        }
    }

    public function chunks(Builder $query, ModelQuery $posts): void
    {
        $query->chunk(100, function (Collection $rows): void {
            foreach ($rows as $row) {
                $this->touch();
            }
            foreach ($rows as $rowAgain) {
            }
        });
        $query->chunk(100, function ($rows): void {
            foreach ($rows as $untypedRow) {
            }
        });
        $query->chunk(callback: function (Collection $rows): void {
            foreach ($rows->map(static fn (\stdClass $row): int => 1) as $namedRow) {
            }
        }, count: 100);
        $posts->where('title')->chunk(100, function (Collection $rows): void {
            foreach ($rows->values() as $model) {
            }
        });
        $query->chunk(100, function (Collection $rows): void {
            $this->drain($rows);
            foreach ($rows as $pastDraining) {
            }
        });
        $query->chunk(100, function (Collection $rows): void {
            $this->kept = $rows;
            $this->touch();
            foreach ($rows as $pastKeeping) {
            }
        });
        $query->chunk(100, function (Collection $rows): void {
            $rows = $rows->filter();
            foreach ($rows as $filteredRow) {
            }
        });
        $query->chunk(100, function (Collection &$rows): void {
            foreach ($rows as $byReference) {
            }
        });
        $query->chunk(100, function (Collection $rows): void {
            $later = function () use ($rows): void {
                foreach ($rows as $inAnotherLambda) {
                }
            };
            $rows->pop();
            $later();
        });
        $query->each(function (\stdClass $rows): void {
            foreach ($rows as $ofAnItem) {
            }
        });
    }

    private function drain(Collection $rows): void
    {
        while ($rows->pop() !== null) {
        }
    }

    private function touch(): void
    {
        $this->kept?->pop();
        $this->kept?->pop();
        $this->kept?->pop();
    }

    public function skipped(Posts $other, ?Posts $maybe): void
    {
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        $maybe?->count($other = $posts->values());
        foreach ($other as $assignedInWhatIsSkipped) {
        }
    }

    public function chained(Posts $other, ?Posts $maybe): void
    {
        $posts = Post::query()->get();
        if ($posts->isEmpty()) {
            return;
        }
        $maybe?->values()->count($other = $posts->values());
        foreach ($other as $assignedFurtherAlong) {
        }
    }

    public function magic(Posts $posts, Draining $draining): void
    {
        $draining->posts = $posts;
        if ($posts->isEmpty()) {
            return;
        }
        $total = $draining->total;
        foreach ($posts as $pastMagicRead) {
        }
    }

    public function plain(Posts $posts, Draining $draining): void
    {
        if ($posts->isEmpty()) {
            return;
        }
        $total = $draining->plain;
        foreach ($posts as $pastPlainRead) {
        }
    }

    /** @param Posts<int, Post> $posts */
    public function itemsByDocblock(Posts $posts): void
    {
        $first = $posts->first();
        if ($first === null) {
            return;
        }
        foreach ($first instanceof Post ? [1] : [] as $ofFirstByDocblock) {
        }
    }
}
