// 通用CRUD工具
package model

import (
	"fmt"
	"log"
)

//	Insert 插入操作
/*func Insert(sql string,args... interface{})(int64,error) {
	stmt, err := DB.Prepare(sql)
	defer stmt.Close()
	if err != nil{
		return 1,err
	}
	result, err := stmt.Exec(args...)
	if err != nil{
		return 1,err
	}
	id, err := result.LastInsertId()
	if err != nil{
		return 1,err
	}
	fmt.Printf("插入成功，ID为%v\n",id)
	return id,nil
}*/
func Insert(sql string, args ...interface{}) (int64, error) {
	//预编译SQL，防SQL注入
	stmt, err := DB.Prepare(sql)
	if err != nil {
		return 0, err
	}
	//函数结束前关闭stmt，释放资源
	defer stmt.Close()
	//执行，args可变参数
	result, err := stmt.Exec(args...)
	if err != nil {
		return 0, err
	}
	//获取自增ID
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	fmt.Printf("插入成功，ID为%v\n", id)
	return id, nil
}

//	Delete 删除操作
/*func Delete(sql string,args... interface{})  {
	stmt, err := DB.Prepare(sql)
	defer stmt.Close()
	CheckErr(err, "SQL语句设置失败")
	result, err := stmt.Exec(args...)
	CheckErr(err, "参数添加失败")
	num, err := result.RowsAffected()
	CheckErr(err,"删除失败")
	fmt.Printf("删除成功，删除行数为%d\n",num)
}*/
func Delete(sql string, args ...interface{}) (int64, error) {
	stmt, err := DB.Prepare(sql)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	result, err := stmt.Exec(args...)
	if err != nil {
		return 0, err
	}
	num, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	fmt.Printf("删除成功，删除行数为%d\n", num)
	return num, nil
}

//	Update 修改操作
/*func Update(sql string,args... interface{})  {
	stmt, err := DB.Prepare(sql)
	defer stmt.Close()
	CheckErr(err, "SQL语句设置失败")
	result, err := stmt.Exec(args...)
	CheckErr(err, "参数添加失败")
	num, err := result.RowsAffected()
	CheckErr(err,"修改失败")
	fmt.Printf("修改成功，修改行数为%d\n",num)
}*/
func Update(sql string, args ...interface{}) (int64, error) {
	stmt, err := DB.Prepare(sql)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	result, err := stmt.Exec(args...)
	if err != nil {
		return 0, err
	}
	num, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	fmt.Printf("修改成功，修改行数为%d\n", num)
	return num, nil
}

// CheckErr 用来校验error对象是否为空
/*func CheckErr(err error,msg string)  {
	if nil != err {
		log.Panicln(msg,err)
	}
}*/

// CheckErr 已废弃，建议直接处理返回的error
// 为了兼容旧代码保留，但改为只记录日志而不panic
func CheckErr(err error, msg string) {
	if err != nil {
		log.Printf("错误: %s, 详情: %v\n", msg, err)
	}
}
