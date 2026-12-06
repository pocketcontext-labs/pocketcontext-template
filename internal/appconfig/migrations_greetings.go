package appconfig

import "ganigeorgiev.com/pocketbase/pocketbase/core"

// The hello-world collection. A new product replaces this file with its own model.
func init() {
	core.AppMigrations.Register(func(app core.App) error {
		signedIn := "@request.auth.id != '' && @request.auth.collectionName = 'users'"
		col := core.NewBaseCollection("greetings")
		col.ListRule = strPtr(signedIn)
		col.ViewRule = strPtr(signedIn)
		col.CreateRule = strPtr(signedIn)
		col.UpdateRule = strPtr(signedIn)
		col.DeleteRule = strPtr(signedIn)
		col.Fields.Add(
			&core.TextField{Name: "message", Required: true, Max: 500},
			&core.AutodateField{Name: "created", OnCreate: true},
			&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true},
		)
		col.Indexes = append(col.Indexes, "CREATE INDEX idx_greetings_created ON greetings (created)")
		return app.Save(col)
	}, func(app core.App) error {
		col, err := app.FindCollectionByNameOrId("greetings")
		if err != nil {
			return err
		}
		return app.Delete(col)
	}, "1810000100_greetings.js")
}
