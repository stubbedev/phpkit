<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Casts\AsCollection;
use Illuminate\Database\Eloquent\Model;

class Post extends Model
{
    const STATUS = 'status';

    protected $table = 'blog_posts';

    protected $fillable = ['title', 'body', self::STATUS];

    protected $guarded = ['id'];

    protected $casts = ['published_at' => 'datetime'];

    protected function casts(): array
    {
        return [
            'options' => AsCollection::using(Option::class),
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
