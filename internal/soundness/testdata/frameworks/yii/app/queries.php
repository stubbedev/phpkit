<?php

namespace App;

use yii\db\Query;

function queries(string $name): void
{
    $query = Person::find();
    $named = Person::find()->named($name);
    $one = Person::find()->one();
    $filtered = Person::find()->where(['id' => 1])->one();
    $all = Person::find()->all();
    $row = Person::find()->asArray()->one();
    $rows = Person::find()->asArray()->all();
    $again = Person::find()->asArray()->asArray(false)->one();
    $ordered = Article::find()->orderBy('id')->limit(1)->all();
    $indexed = Article::find()->indexBy('title')->all();
    $columned = Article::find()->select('title')->column();
    $scalar = Article::find()->select('title')->scalar();
    $count = Article::find()->count();
    $exists = Article::find()->exists();
    $sum = Article::find()->sum('id');
    $found = Article::findOne(1);
    $absent = Article::findOne(99);
    $several = Article::findAll([1, 2]);
    $with = Article::find()->with('author')->all();
    $plain = (new Query())->from('article')->all();
    $plainOne = (new Query())->from('article')->one();
    $commanded = \Yii::$app->db->createCommand('SELECT * FROM article')->queryAll();
    foreach (Article::find()->each() as $each) {
        $title = $each;
    }
    foreach (Article::find()->batch() as $batch) {
        $articles = $batch;
    }
}

function records(): void
{
    foreach ([1, 2] as $id) {
        $person = Person::findOne($id);
        if ($person === null) {
            return;
        }
        $key = $person->id;
        $name = $person->name;
        $created = $person->created_at;
        $articles = $person->articles;
        $first = $person->first;
        $label = $person->label;
        $articlesQuery = $person->getArticles();
        $viaOne = $person->getArticles()->one();
        $viaAll = $person->getArticles()->all();
        $viaFirst = $person->getFirst()->one();
        $hidden = $person->hide();
        $isHidden = $person->isHidden;
        $attribute = $person->attribute;
        $owned = $person->owned();
        $createdAttribute = $person->createdAtAttribute;
        $attributes = $person->attributes;
        $new = $person->isNewRecord;
        $saved = $person->save();
        $errors = $person->errors;
    }
    foreach ([1, 2] as $id) {
        $article = Article::findOne($id);
        if ($article === null) {
            return;
        }
        $title = $article->title;
        $score = $article->score;
        $author = $article->author;
        $authorQuery = $article->getAuthor();
        $viaAuthor = $article->getAuthor()->one();
    }
}
