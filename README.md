# TemplGen

## WIP
Project still on development

## Description
Simple code generator tool, uses go templates for generating (prebuilt templates for now), have simple web UI on htmx. Generator made for layered project structure;

## Usage
- Start project, there will be the web page on localhost:8080;
- On first page set path to project folder where you want to generate code (full path). For now it takes only go projects (it checks go.mod file);
- On second page set folders for layers (path in project folder);
- On third page make entity and generate it!

#### TODO
- Make selected templates generation instead of fixed in project_page
- Config save in projects
- Page navigation
- (?) Maybe make possible to generate in every project (folder), not only go
