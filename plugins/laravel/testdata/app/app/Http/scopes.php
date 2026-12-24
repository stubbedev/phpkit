<?php
namespace App\Http;

use App\Builders\PageBuilder;
use App\Models\Scoped\Article;
use App\Models\Scoped\Page;
use App\Models\Scoped\Review;
use App\Models\Scoped\Story;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Model;

function scopes(Article $article): void
{
    $active = Article::query()->active();
    $badActive = Article::query()->active('no');
    $chained = Article::query()->active()->titled('a')->popular(1)->first();
    $total = Article::query()->total();
    $staticTotal = Article::total();
    $titled = Article::query()->titled('a');
    $missingTitle = Article::query()->titled();
    $ofClass = Article::query()->ofClass(Article::class, $article);
    $anyOf = Article::query()->anyOf(1, 2, 3);
    $count = Article::query()->count();
    $tagged = Article::query()->tagged(1);
    $popular = Article::query()->popular(5);
    $badPopular = Article::query()->popular('x');
    $staticPopular = Article::popular(5);
    $badStaticPopular = Article::popular('x');
    $instancePopular = $article->popular(5);
    $shared = Article::query()->shared();
    $secret = Article::query()->secret();
    $nothing = Article::query()->nothing();
    $ownIncrement = $article->increment('votes');
    $builderIncrement = $article->replies()->increment('votes');
    $tooMany = Article::query()->count(1);
    $anyCase = Article::query()->ACTIVE();
    $newQuery = $article->newQuery()->active();
    $where = Article::where('a', 1)->active();
    $whereIn = Article::whereIn('a', [1])->active();
    $related = $article->replies()->active();
    $relatedPopular = $article->replies()->popular(1);
    $badRelatedPopular = $article->replies()->active()->popular('x');
    $relatedWhere = $article->replies()->where('a', 1)->active();
    $relatedLong = $article->stories()->long();
    $relatedTrending = $article->stories()->trending();
    $trending = Story::query()->trending();
    $long = Story::query()->long();
    $longTrending = Story::query()->long()->trending()->first();
    $page = Page::query()->long();
    $pageVisible = Page::query()->long()->visible();
    $pageHidden = Page::query()->hidden();
    $review = Review::query()->active();
    $reviewFirst = Review::query()->popular(1)->first();
    $reference = Article::query()->popular(...);
    $instanceReference = $article->popular(...);
    $staticReference = Article::popular(...);
}

/**
 * @param Builder<Model> $model
 * @param Builder<Article>|Builder<Story> $either
 * @param Builder<Article|Story> $mixed
 * @param Builder<*> $any
 * @param Builder<Article>|Builder<Review> $both
 */
function builders(Builder $raw, Builder $model, $either, $mixed, $any, \Illuminate\Contracts\Database\Eloquent\Builder $contract, $both): void
{
    $onRaw = $raw->active();
    $onModel = $model->active();
    $onEither = $either->active();
    $onMixed = $mixed->active();
    $onMixedLong = $mixed->long();
    $onAny = $any->active();
    $onContract = $contract->active();
    $onBoth = $both->active();
}

/**
 * @template T of Article
 * @param Builder<T> $builder
 */
function generic(Builder $builder): void
{
    $scoped = $builder->active();
    $scopedFirst = $builder->active()->first();
}

class Draft extends Article
{
    public function inside(): void
    {
        $native = $this->popular(Article::query(), 3);
        $queried = static::query()->popular(3);
        $badQueried = Article::query()->popular('x');
    }
}

class DraftBuilder extends PageBuilder
{
    public function inside(): void
    {
        $long = $this->long();
        $native = $this->hidden();
    }
}
