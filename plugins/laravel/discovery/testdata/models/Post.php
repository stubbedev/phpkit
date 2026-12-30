<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Casts\AsBinary;
use Illuminate\Database\Eloquent\Casts\AsCollection;
use Illuminate\Database\Eloquent\Casts\AsEnumCollection;
use Illuminate\Database\Eloquent\Model;

class Post extends Model
{
    const STATUS = 'status';

    const CREATED_AT = 'made_at';

    const UPDATED_AT = null;

    const DELETED_AT = self::STATUS . '_gone';

    protected $table = 'blog_posts';

    protected $primaryKey = 'uuid';

    protected $keyType = 'string';

    public $incrementing = false;

    public $timestamps = true;

    protected $fillable = ['title', 'body', self::STATUS];

    protected $guarded = ['id'];

    protected $casts = ['published_at' => 'datetime', 'options' => AsCollection::using(Option::class)];

    protected function casts(): array
    {
        return [
            'tags' => 'array',
            'is_' . 'draft' => 'boolean',
        ];
    }

    public function author()
    {
        return $this->belongsTo(User::class, 'author_id');
    }

    public function comments()
    {
        return $this->hasMany(Comment::class)->latest();
    }

    public function editor()
    {
        return $this->belongsTo(foreignKey: 'editor_id', related: User::class);
    }

    public function commentable()
    {
        return $this->morphTo('commentable');
    }

    public function title(): string
    {
        return $this->title;
    }
}

class Plain
{
    public function helper()
    {
        return $this->other();
    }
}

class Unread extends Model
{
    protected $table;

    protected $casts = [...self::CASTS];

    public $timestamps = SOME_CONSTANT;

    protected function casts(): array
    {
        return ['price' => 'integer', 'options' => AsCollection::using(Option::class)];
    }
}

class PartialCasts extends Model
{
    protected $casts = ['total' => 'integer', 'options' => AsCollection::using(Option::class), ...self::UNREADABLE, 'number' => 'integer', UNREADABLE => 'array'];

    protected function casts(): array
    {
        return ['price' => 'integer', ...self::UNREADABLE];
    }
}

class RewrittenCasts extends Model
{
    protected $casts = ['total' => 'integer', ...['total' => 'float']];
}

class NestedReturn extends Model
{
    protected function casts(): array
    {
        $cast = function () {
            return 'integer';
        };
        return ['price' => $cast()];
    }
}

class Renamed extends Model
{
    protected $table = [-5 => 'old_posts', 'posts'][-4];
}

class SpreadCasts extends Model
{
    protected $casts = ['options' => 'array', ...['options' => AsCollection::using(Option::class)]];
}

class BranchedCasts extends Model
{
    protected function casts(): array
    {
        $fallback = function () {
            return ['price' => 'float'];
        };
        if (rand(0, 1)) {
            return ['price' => 'integer', 'total' => 'integer'];
        }
        return ['total' => 'float', 'paid' => 'boolean'];
    }
}

class BuiltCasts extends Model
{
    protected function casts(): array
    {
        return [
            'tones' => AsEnumCollection::of(Tone::class),
            'options' => ascollection::USING(Option::class),
            'mapped' => AsCollection::of([Option::class, 'from']),
            'named' => AsCollection::using(map: Option::class, class: Options::class),
            'nullable' => AsCollection::nullable(),
            'id' => AsBinary::uuid(),
            'missing' => AsEnumCollection::of(),
            'unknown' => AsEnumCollection::of($this->tone),
        ];
    }
}
