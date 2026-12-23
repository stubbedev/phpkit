<?php

namespace App\Models;

use App\Entities\Article;
use CodeIgniter\Model;

class ArticleModel extends Model
{
    protected $table = 'articles';
    protected $returnType = Article::class;
    protected $allowedFields = ['title', 'body'];
}
