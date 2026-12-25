//go:build windows
package main
var buildGroup []uintptr
func buildBuildPane(parent uintptr){
 buildGroup=nil
 add:=func(h uintptr){buildGroup=append(buildGroup,h)}
 add(panelLabel(parent,"Build Runner",282,120,400,28,fontMain))
 add(panelLabel(parent,"Project build - Local only - No cloud",282,150,600,22,fontSmall))
 add(edit(parent,"go build ./...",282,190,500,28,0))
 add(edit(parent,"E:\\SKThunder",800,190,300,28,0))
 add(edit(parent,"300",1120,190,80,28,0))
 add(button(parent,"Cancel",1220,190,100,28,0,"secondary"))
 add(edit(parent,"Koi build nahi - Build dabao",282,240,1100,500,0))
 add(button(parent,"Clear",282,760,100,28,0,"secondary"))
 add(button(parent,"Copy log",400,760,120,28,0,"secondary"))
 add(button(parent,"Artifacts",540,760,120,28,0,"secondary"))
}
