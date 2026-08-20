package model

import (
	"encoding/json"
	"errors"
	"log"
	errno "myapi/pkg/error"
)

type User struct {
	UserName string `json:"user_name"`
	Password string `json:"password"`
}

// 查询用户
func (user *User) SelectUserByName(name string) error {
	stmt, err := DB.Prepare("SELECT user_name,password FROM user WHERE user_name=?")
	if err != nil {
		return err
	}
	defer stmt.Close()
	//先执行查询
	rows, err := stmt.Query(name)
	//立即判断有没有错误
	if err != nil {
		return err
	}
	//没有错误后执行
	defer rows.Close()

	// 数据处理
	for rows.Next() {
		//把查询结果赋值给调用者
		rows.Scan(&user.UserName, &user.Password)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return nil
}

// 删除用户
func (user *User) DeleteUserByName(name string) (int64, error) {
	//调用model/model.go中的Delete通用函数
	return Delete("DELETE FROM user WHERE user_name=?", name)

}

func (user *User) UpdateUserPassword(name, newPwd string) (int64, error) {
	return Update("UPDATE user SET password=? WHERE user_name=?", newPwd, name)
}

// Validate the fields.简单校验
func (u *User) Validate() error {
	if u.UserName == "" || u.Password == "" {
		return errors.New(errno.ErrValidation.Message)
	}
	return nil
}

// 添加用户
func (user *User) Create() (int64, error) {
	id, err := Insert("INSERT INTO  user(user_name,password) values (?,?)", user.UserName, user.Password)
	if err != nil {
		return 1, err
	}

	return id, nil
}

func (user *User) UserToJson() string {
	jsonStr, err := json.Marshal(user)
	if err != nil {
		log.Println(err)
	}
	return string(jsonStr)
}

func (user *User) JsonToUser(jsonBlob string) error {
	err := json.Unmarshal([]byte(jsonBlob), &user)
	if err != nil {
		return err
	}
	return nil
}
