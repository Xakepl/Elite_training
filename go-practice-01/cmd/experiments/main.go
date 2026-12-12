package main

import (
	"html/template"
	"net/http"
)

// Вместо Parse можно не писать прям в коде html,
// а хранить в отдельном файле и использовать ParseFiles("index.html") и т.д.
var indexTemplate = template.Must(template.New("index").Parse(`
<!DOCTYPE html>
<html>
<head>
    <title>My page</title>
</head>
<body>
    <h1>Всем привет!</h1>
	<h2>Меня зовут MissX. Это моя страница. </h2>
	<h3>мой тг: @mrsXakepl 
	мой гитхаб: https://github.com/Xakepl</h3>
	<h5><s>Круто, ничего не успеваю по практикам, а эксперементирую с html тут.</s> </h5>
</body>
</html>
`))

// TODO: Залезть в почту, достать презентацию с мастер-класса по рисованию в css
// и использовать какие-то элементы тут
// TODO: Реализовать а я не знаю что тут можно придумать
func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		indexTemplate.Execute(w, nil) //Вывод html?
	})
	http.ListenAndServe(":8080", nil)
}
