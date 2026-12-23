<?php

use Migrations\BaseMigration;

class CreateLibrary extends BaseMigration
{
    public function change(): void
    {
        $this->table('articles')
            ->addColumn('title', 'string')
            ->addColumn('body', 'text', ['null' => true])
            ->addColumn('published', 'boolean')
            ->addColumn('rating', 'decimal', ['null' => true])
            ->addColumn('score', 'float')
            ->addColumn('options', 'json')
            ->addColumn('created', 'datetime', ['null' => true])
            ->addColumn('printed_on', 'date')
            ->addColumn('opens_at', 'time')
            ->addColumn('person_id', 'integer', ['null' => true])
            ->create();
        $this->table('people')->addColumn('name', 'string')->create();
        $this->table('remarks')->addColumn('text', 'string')->addColumn('article_id', 'integer')->create();
        $this->table('tags')->addColumn('label', 'string')->create();
        $this->table('articles_tags')->addColumn('article_id', 'integer')->addColumn('tag_id', 'integer')->create();
    }
}
