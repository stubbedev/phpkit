<?php

namespace App\Checks;

use App\Enums\Genre;
use App\Models\Author;
use App\Models\Book;
use Illuminate\Database\Eloquent\Builder;

function attributes(): void
{
    $author = Author::query()->firstOrFail();
    $id = $author->id;
    $name = $author->name;
    $email = $author->email;
    $active = $author->active;
    $created = $author->created_at;
    $initials = $author->initials;
    $shouted = $author->shouted_name;
    $second = Author::query()->where('name', 'Bo')->first();
    $missing = $second?->email;
}

function casts(): void
{
    foreach (Book::query()->orderBy('id')->get() as $key => $book) {
        $pages = $book->pages;
        $rating = $book->rating;
        $price = $book->price;
        $tags = $book->tags;
        $genre = $book->genre;
        $value = $book->genre->value;
        $published = $book->published_on;
        $deleted = $book->deleted_at;
        $owner = $book->author_id;
    }
}

function finds(): void
{
    $found = Author::find(1);
    $absent = Author::find(99);
    $several = Author::find([1, 2]);
    $made = Author::firstOrNew(['name' => 'New']);
    $created = Author::firstOrCreate(['name' => 'Ada']);
    $updated = Author::updateOrCreate(['name' => 'Bo'], ['email' => null]);
    $all = Author::all();
    $count = Author::count();
    $exists = Author::where('name', 'Ada')->exists();
    $max = Book::max('pages');
    $sum = Book::sum('pages');
    $average = Book::avg('pages');
    $value = Author::where('id', 1)->value('name');
    $names = Author::pluck('name');
    $keyed = Author::pluck('name', 'id');
    $either = Author::findOr(99, fn (): string => 'none');
    $sole = Author::where('name', 'Ada')->sole();
    $keys = $all->modelKeys();
}

function relations(): void
{
    $author = Author::with('books')->findOrFail(1);
    $books = $author->books;
    $first = $author->books->first();
    $relation = $author->books();
    $counted = $author->books()->count();
    $latest = $author->latestBook;
    $made = $author->books()->make(['title' => 'Three']);
    $book = Book::query()->firstOrFail();
    $owner = $book->author;
    $name = $book->author?->name;
    $has = Author::has('books')->get();
    $with = Author::withCount('books')->get();
    $where = Author::whereHas('books', fn (Builder $query): Builder => $query->where('pages', '>', 100))->get();
}

function builders(): void
{
    $active = Author::query()->active()->get();
    $scoped = Author::active()->first();
    $query = Author::where('active', true);
    $ordered = Author::orderBy('name')->limit(1)->get();
    $page = Author::paginate(1);
    $simple = Author::simplePaginate(1);
    $items = $page->items();
    $total = $page->total();
    $trashed = Book::withTrashed()->count();
    $chunked = Author::query()->chunk(1, function ($authors): bool {
        $chunk = $authors;

        return true;
    });
    $lazy = Author::query()->lazy()->first();
    $cursor = Author::query()->cursor()->first();
    $sql = Author::where('id', 1)->toSql();
    $deleted = Book::where('id', 99)->delete();
    $changed = Book::where('id', 1)->update(['pages' => 121]);
    $base = Author::query()->toBase()->first();
}

function persisted(): void
{
    $author = new Author(['name' => 'Cy']);
    $saved = $author->save();
    $changed = $author->wasChanged();
    $dirty = $author->isDirty('name');
    $original = $author->getOriginal('name');
    $attributes = $author->getAttributes();
    $array = $author->toArray();
    $json = $author->toJson();
    $fresh = $author->fresh();
    $refreshed = $author->refresh();
    $copied = $author->replicate();
    $key = $author->getKey();
    $removed = $author->delete();
    $gone = $author->fresh();
}

function enums(): void
{
    $science = Book::where('genre', Genre::Science)->firstOrFail()->genre;
    $match = match ($science) {
        Genre::Fiction => 'f',
        Genre::Science => 's',
    };
}
