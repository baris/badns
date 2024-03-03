NAME        := badns
VERSION     := 0.0.1
SRCDIR      := cmd
PKGS        := pkg/glitch
SOURCES     := $(foreach pkg, $(PKGS), $(wildcard $(SRCDIR)/$(pkg)/*.go))

# symlinks confuse go tools, let's not mess with it and use -L
#GOPATH  := $(shell pwd -L)
#export GOPATH

PATH := bin:$(PATH)
export PATH
all: clean $(NAME)

.PHONY: clean
clean:
	@echo Cleaning $(NAME)...
	@rm -f $(NAME) $(SRCDIR)/$(NAME)/$(NAME)

$(SRCDIR)/$(NAME)/$(NAME): $(SOURCES)
	@echo Building $(NAME)...
	@cd $(SRCDIR)/$(NAME) && go build
	@mv $@ $(NAME)

$(NAME): $(SRCDIR)/$(NAME)/$(NAME)
