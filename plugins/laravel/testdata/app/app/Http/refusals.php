<?php
namespace App\Http;

use App\Models\Refusing\AnyScope;
use App\Models\Refusing\Forwarding;
use App\Models\Refusing\MissingTrait;
use App\Models\Refusing\OwnQuery;
use App\Models\Refusing\Root;
use App\Models\Scoped\Article;
use App\Models\Scoped\Page;
use App\Models\Scoped\Story;
use Illuminate\Database\Eloquent\Builder;

/**
 * @template T of Article
 * @param Builder<Article>|Builder<Story> $either
 * @param Builder<Article|Story> $mixed
 * @param Builder<T> $generic
 */
function refused($either, Builder $mixed, Builder $generic): void
{
    Article::query()->active()->nothing();
    Article::query()->where('a', 1)->nothing();
    Page::query()->nothing();
    Page::query()->absent();
    $either->nothing();
    $mixed->nothing();
    $generic->nothing();
    $reference = Article::query()->nothing(...);
}

/**
 * @param Builder<Article|Story> $mixed
 * @param Builder<Root> $abstract
 */
function accepted(Builder $mixed, Builder $abstract): void
{
    Article::query()->whereTitle('a');
    Article::query()->whereIn('a', [1]);
    Article::query()->globalMacro();
    Article::query()->queryMacro();
    Article::query()->localMacro(1);
    Article::query()->localMacro('a');
    $mixed->active();
    $mixed->trending();
    $abstract->nothing();
    AnyScope::query()->nothing();
    OwnQuery::query()->nothing();
    Forwarding::query()->nothing();
    MissingTrait::query()->nothing();
}
