package utils

import (
	"bytes"
	"html/template"
	"path/filepath"
)

var templates=map[string]*template.Template{}

func LoadTemplates() error {
	files,_:=filepath.Glob("templates/*.html")
	for _,f:=range files{
		t,err:=template.ParseFiles(f)
		if err!=nil{
			return err
		}
		templates[filepath.Base(f)]=t
	}
	return nil
}

func RenderTemplate(name string,data interface{}) (string,error){
	t,ok:=templates[name]
	if !ok{
		return renderFallback(data)
	}
	var buf bytes.Buffer
	if err:=t.Execute(&buf,data);err!=nil{
		return renderFallback(data)
	}
	return buf.String(),nil
}

func renderFallback(data interface{}) (string,error){
	fallback:=`<html><body><p>验证码：{{.Code}}</p></body></html>`
	t:=template.Must(template.New("fallback").Parse(fallback))
	var buf bytes.Buffer
	t.Execute(&buf,data)
	return buf.String(),nil
}