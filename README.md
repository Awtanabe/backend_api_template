### Go バージョン

1.25

### マイグレーション

```
 migrate -path db/migrations -database "mysql://user:password@tcp(localhost:3306)/dbname" up


  // 初期設定
  migrate -path db/migrations -database "mysql://root:password@tcp(localhost:3306)/shoppinglist" up
```