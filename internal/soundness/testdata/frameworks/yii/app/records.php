<?php

namespace App;

use yii\behaviors\TimestampBehavior;
use yii\db\ActiveQuery;
use yii\db\ActiveRecord;
use yii\web\IdentityInterface;

/**
 * @extends ActiveQuery<Person>
 */
class PersonQuery extends ActiveQuery
{
    public function named(string $name): static
    {
        return $this->andWhere(['name' => $name]);
    }
}

/**
 * @property int $id
 * @property string $name
 * @property int|null $created_at
 */
final class Person extends ActiveRecord implements IdentityInterface
{
    public function init(): void
    {
        parent::init();
        $this->id = 0;
        $this->name = '';
    }

    public static function find()
    {
        return new PersonQuery(static::class);
    }

    public function behaviors()
    {
        return [
            ['class' => TimestampBehavior::class, 'updatedAtAttribute' => false],
            'hidden' => Hidden::class,
        ];
    }

    public function getArticles()
    {
        return $this->hasMany(Article::class, ['person_id' => 'id']);
    }

    public function getFirst()
    {
        return $this->hasOne(Article::class, ['person_id' => 'id']);
    }

    public function getLabel(): string
    {
        return $this->name . '!';
    }

    public static function findIdentity($id)
    {
        return static::findOne($id);
    }

    public static function findIdentityByAccessToken($token, $type = null)
    {
        return null;
    }

    public function getId(): int
    {
        return $this->id;
    }

    public function getAuthKey()
    {
        return null;
    }

    public function validateAuthKey($authKey)
    {
        return true;
    }
}

/**
 * @property int $id
 * @property string $title
 * @property float|null $score
 * @property int|null $person_id
 */
class Article extends ActiveRecord
{
    public function getAuthor()
    {
        return $this->hasOne(Person::class, ['id' => 'person_id']);
    }
}
